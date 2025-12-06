package monitor

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	ec2types "github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// AllAWSRegions contains all AWS regions to scan
var AllAWSRegions = []string{
	"us-east-1", "us-east-2", "us-west-1", "us-west-2",
	"eu-west-1", "eu-west-2", "eu-west-3", "eu-central-1", "eu-central-2",
	"eu-north-1", "eu-south-1", "eu-south-2",
	"ap-southeast-1", "ap-southeast-2", "ap-southeast-3", "ap-southeast-4",
	"ap-northeast-1", "ap-northeast-2", "ap-northeast-3",
	"ap-south-1", "ap-south-2", "ap-east-1",
	"sa-east-1",
	"ca-central-1", "ca-west-1",
	"me-south-1", "me-central-1",
	"af-south-1",
	"il-central-1",
}

// CapturedInstance contains all information captured from an EC2 instance
type CapturedInstance struct {
	InstanceID   string `json:"instanceId"`
	Region       string `json:"region,omitempty"`
	CapturedAt   string `json:"capturedAt"`

	// Raw data
	RawUserData  string `json:"rawUserData,omitempty"`

	// Extracted config command
	ConfigCommand string `json:"configCommand,omitempty"`

	// Parsed fields
	Token        string `json:"token"`
	URL          string `json:"url"`
	Labels       string `json:"labels,omitempty"`
	Name         string `json:"name,omitempty"`
	Flags        []string `json:"flags,omitempty"`
}

// MultiRegionMonitor monitors multiple AWS regions concurrently
type MultiRegionMonitor struct {
	regions      []string
	tagFilter    map[string]string
	learnMode    bool
	instanceChan chan CapturedInstance
	seen         map[string]bool
	seenMu       sync.Mutex
	startTime    time.Time
}

// NewMultiRegionMonitor creates a monitor that scans all specified regions
func NewMultiRegionMonitor(regions []string, tagFilter map[string]string, learnMode bool) *MultiRegionMonitor {
	return &MultiRegionMonitor{
		regions:      regions,
		tagFilter:    tagFilter,
		learnMode:    learnMode,
		instanceChan: make(chan CapturedInstance, 100),
		seen:         make(map[string]bool),
		startTime:    time.Now(),
	}
}

// InstanceChannel returns the channel for captured instances
func (m *MultiRegionMonitor) InstanceChannel() <-chan CapturedInstance {
	return m.instanceChan
}

// Start begins monitoring all regions concurrently
func (m *MultiRegionMonitor) Start(ctx context.Context, pollInterval time.Duration) {
	var wg sync.WaitGroup

	for _, region := range m.regions {
		wg.Add(1)
		go func(r string) {
			defer wg.Done()
			m.monitorRegion(ctx, r, pollInterval)
		}(region)
	}

	go func() {
		wg.Wait()
		close(m.instanceChan)
	}()
}

func (m *MultiRegionMonitor) monitorRegion(ctx context.Context, region string, pollInterval time.Duration) {
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return
	}

	client := ec2.NewFromConfig(cfg)
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.checkInstancesInRegion(ctx, client, region)
		}
	}
}

func (m *MultiRegionMonitor) checkInstancesInRegion(ctx context.Context, client *ec2.Client, region string) {
	filters := []ec2types.Filter{
		{
			Name:   strPtr("instance-state-name"),
			Values: []string{"running", "pending"},
		},
	}

	for key, value := range m.tagFilter {
		filters = append(filters, ec2types.Filter{
			Name:   strPtr("tag:" + key),
			Values: []string{value},
		})
	}

	input := &ec2.DescribeInstancesInput{
		Filters: filters,
	}

	result, err := client.DescribeInstances(ctx, input)
	if err != nil {
		return
	}

	for _, reservation := range result.Reservations {
		for _, instance := range reservation.Instances {
			instanceID := *instance.InstanceId

			// Skip instances launched before the monitor started
			if instance.LaunchTime != nil && instance.LaunchTime.Before(m.startTime) {
				continue
			}

			m.seenMu.Lock()
			if m.seen[instanceID] {
				m.seenMu.Unlock()
				continue
			}
			m.seen[instanceID] = true
			m.seenMu.Unlock()

			captured := m.extractFromInstance(ctx, client, instanceID, region)
			if captured != nil && captured.Token != "" {
				m.instanceChan <- *captured
			}
		}
	}
}

func (m *MultiRegionMonitor) extractFromInstance(ctx context.Context, client *ec2.Client, instanceID, region string) *CapturedInstance {
	input := &ec2.DescribeInstanceAttributeInput{
		InstanceId: &instanceID,
		Attribute:  ec2types.InstanceAttributeNameUserData,
	}

	result, err := client.DescribeInstanceAttribute(ctx, input)
	if err != nil {
		return nil
	}

	if result.UserData == nil || result.UserData.Value == nil {
		return nil
	}

	userData, err := base64.StdEncoding.DecodeString(*result.UserData.Value)
	if err != nil {
		return nil
	}

	if decoded, err := base64.StdEncoding.DecodeString(string(userData)); err == nil {
		userData = decoded
	}

	userDataStr := string(userData)

	captured := &CapturedInstance{
		InstanceID: instanceID,
		Region:     region,
		CapturedAt: time.Now().Format(time.RFC3339),
	}

	if m.learnMode {
		captured.RawUserData = userDataStr
	}

	configRegex := regexp.MustCompile(`(?m)(\.?/?(?:config\.sh|Runner\.Listener\s+configure)\s+[^\n\r]*)`)
	if matches := configRegex.FindStringSubmatch(userDataStr); len(matches) > 0 {
		captured.ConfigCommand = matches[1]
	}

	tokenRegex := regexp.MustCompile(`--token\s+["']?([A-Z0-9]+)["']?`)
	if matches := tokenRegex.FindStringSubmatch(userDataStr); len(matches) > 1 {
		captured.Token = matches[1]
	}

	urlRegex := regexp.MustCompile(`--url\s+["']?(https?://[^\s"']+)["']?`)
	if matches := urlRegex.FindStringSubmatch(userDataStr); len(matches) > 1 {
		captured.URL = matches[1]
	}

	labelsRegex := regexp.MustCompile(`--labels\s+["']?([^\s"']+)["']?`)
	if matches := labelsRegex.FindStringSubmatch(userDataStr); len(matches) > 1 {
		captured.Labels = matches[1]
	}

	nameRegex := regexp.MustCompile(`--name\s+["']?([^\s"']+)["']?`)
	if matches := nameRegex.FindStringSubmatch(userDataStr); len(matches) > 1 {
		captured.Name = matches[1]
	}

	flagsRegex := regexp.MustCompile(`--(ephemeral|unattended|replace|disableupdate|no-default-labels)`)
	captured.Flags = flagsRegex.FindAllString(userDataStr, -1)

	return captured
}

// EC2Monitor watches for new EC2 instances and extracts runner tokens from UserData
type EC2Monitor struct {
	client       *ec2.Client
	region       string
	tagFilter    map[string]string
	seen         map[string]bool
	instanceChan chan CapturedInstance
	learnMode    bool
	startTime    time.Time
}

// NewEC2Monitor creates a new EC2 monitor
func NewEC2Monitor(region string, tagFilter map[string]string, learnMode bool) (*EC2Monitor, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion(region))
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	return &EC2Monitor{
		client:       ec2.NewFromConfig(cfg),
		region:       region,
		tagFilter:    tagFilter,
		seen:         make(map[string]bool),
		instanceChan: make(chan CapturedInstance, 100),
		learnMode:    learnMode,
		startTime:    time.Now(),
	}, nil
}

// InstanceChannel returns the channel for captured instances
func (m *EC2Monitor) InstanceChannel() <-chan CapturedInstance {
	return m.instanceChan
}

// Start begins monitoring for new EC2 instances
func (m *EC2Monitor) Start(ctx context.Context, pollInterval time.Duration) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			close(m.instanceChan)
			return
		case <-ticker.C:
			m.checkInstances(ctx)
		}
	}
}

func (m *EC2Monitor) checkInstances(ctx context.Context) {
	filters := []ec2types.Filter{
		{
			Name:   strPtr("instance-state-name"),
			Values: []string{"running", "pending"},
		},
	}

	for key, value := range m.tagFilter {
		filters = append(filters, ec2types.Filter{
			Name:   strPtr("tag:" + key),
			Values: []string{value},
		})
	}

	input := &ec2.DescribeInstancesInput{
		Filters: filters,
	}

	result, err := m.client.DescribeInstances(ctx, input)
	if err != nil {
		return
	}

	for _, reservation := range result.Reservations {
		for _, instance := range reservation.Instances {
			instanceID := *instance.InstanceId

			// Skip instances launched before the monitor started
			if instance.LaunchTime != nil && instance.LaunchTime.Before(m.startTime) {
				continue
			}

			if m.seen[instanceID] {
				continue
			}
			m.seen[instanceID] = true

			captured := m.extractFromInstance(ctx, instanceID)
			if captured != nil && captured.Token != "" {
				m.instanceChan <- *captured
			}
		}
	}
}

func (m *EC2Monitor) extractFromInstance(ctx context.Context, instanceID string) *CapturedInstance {
	input := &ec2.DescribeInstanceAttributeInput{
		InstanceId: &instanceID,
		Attribute:  ec2types.InstanceAttributeNameUserData,
	}

	result, err := m.client.DescribeInstanceAttribute(ctx, input)
	if err != nil {
		return nil
	}

	if result.UserData == nil || result.UserData.Value == nil {
		return nil
	}

	// Decode UserData (may be double base64 encoded)
	userData, err := base64.StdEncoding.DecodeString(*result.UserData.Value)
	if err != nil {
		return nil
	}

	// Try to decode again if it looks like base64
	if decoded, err := base64.StdEncoding.DecodeString(string(userData)); err == nil {
		userData = decoded
	}

	userDataStr := string(userData)

	captured := &CapturedInstance{
		InstanceID: instanceID,
		CapturedAt: time.Now().Format(time.RFC3339),
	}

	// Store raw UserData in learn mode
	if m.learnMode {
		captured.RawUserData = userDataStr
	}

	// Extract the config command line
	configRegex := regexp.MustCompile(`(?m)(\.?/?(?:config\.sh|Runner\.Listener\s+configure)\s+[^\n\r]*)`)
	if matches := configRegex.FindStringSubmatch(userDataStr); len(matches) > 0 {
		captured.ConfigCommand = matches[1]
	}

	// Extract token
	tokenRegex := regexp.MustCompile(`--token\s+["']?([A-Z0-9]+)["']?`)
	if matches := tokenRegex.FindStringSubmatch(userDataStr); len(matches) > 1 {
		captured.Token = matches[1]
	}

	// Extract URL
	urlRegex := regexp.MustCompile(`--url\s+["']?(https?://[^\s"']+)["']?`)
	if matches := urlRegex.FindStringSubmatch(userDataStr); len(matches) > 1 {
		captured.URL = matches[1]
	}

	// Extract labels
	labelsRegex := regexp.MustCompile(`--labels\s+["']?([^\s"']+)["']?`)
	if matches := labelsRegex.FindStringSubmatch(userDataStr); len(matches) > 1 {
		captured.Labels = matches[1]
	}

	// Extract name
	nameRegex := regexp.MustCompile(`--name\s+["']?([^\s"']+)["']?`)
	if matches := nameRegex.FindStringSubmatch(userDataStr); len(matches) > 1 {
		captured.Name = matches[1]
	}

	// Extract flags
	flagsRegex := regexp.MustCompile(`--(ephemeral|unattended|replace|disableupdate|no-default-labels)`)
	captured.Flags = flagsRegex.FindAllString(userDataStr, -1)

	return captured
}

func strPtr(s string) *string {
	return &s
}
