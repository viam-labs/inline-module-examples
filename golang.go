package inlinegenericservice

import (
	"context"
	"errors"
	"fmt"

	"go.viam.com/rdk/logging"
	"go.viam.com/rdk/resource"
	generic "go.viam.com/rdk/services/generic"
    servo "go.viam.com/rdk/components/servo"
    sensor "go.viam.com/rdk/components/sensor"
)

var (
	GenericService   = resource.NewModel("michaellee1019", "inline-help-example-golang", "generic-service")
	errUnimplemented = errors.New("unimplemented")
)

func init() {
	resource.RegisterService(generic.API, GenericService,
		resource.Registration[resource.Resource, *Config]{
			Constructor: newGenericService,
		},
	)
}

// Config holds the component's attributes from the robot config JSON.
type Config struct {
	SensorRangeStart float64 `json:"sensor_range_start"`
	SensorRangeEnd   float64 `json:"sensor_range_end"`

       // Optional attributes
	ServoAngleMin    *int64 `json:"servo_angle_min"`
	ServoAngleMax    *int64 `json:"servo_angle_max"`
       Reversed         *bool  `json:"reversed"`

       // Will be explained later
	Servo            string  `json:"servo"`
	Sensor           string  `json:"sensor"`
}

func (cfg *Config) Validate(path string) ([]string, []string, error) {
	// Required numeric fields (0 treated as invalid / missing)
	if cfg.SensorRangeStart == 0 {
		return nil, nil, fmt.Errorf(
			"%s: attribute 'sensor_range_start' is required and must be a non-zero number",
			path,
		)
	}
	if cfg.SensorRangeEnd == 0 {
		return nil, nil, fmt.Errorf(
			"%s: attribute 'sensor_range_end' is required and must be a non-zero number",
			path,
		)
	}

	// Optional but recommended: ensure start < end
	if cfg.SensorRangeStart >= cfg.SensorRangeEnd {
		return nil, nil, fmt.Errorf(
			"%s: 'sensor_range_start' must be less than 'sensor_range_end'",
			path,
		)
	}

	requiredDeps := []string{}

	// Required string fields
	if cfg.Servo == "" {
		return nil, nil, fmt.Errorf(
			"%s: attribute 'servo' (non-empty string) is required",
			path,
		)
	}
	requiredDeps = append(requiredDeps, cfg.Servo)

	if cfg.Sensor == "" {
		return nil, nil, fmt.Errorf(
			"%s: attribute 'sensor' (non-empty string) is required",
			path,
		)
	}
	requiredDeps = append(requiredDeps, cfg.Sensor)

	// No optional deps
	return requiredDeps, []string{}, nil
}

type genericService struct {
	resource.AlwaysRebuild

	name resource.Name

	logger logging.Logger
	cfg    *Config

	cancelCtx  context.Context
	cancelFunc func()
    servo  servo.Servo
	sensor sensor.Sensor

	sensorRangeStart float64
	sensorRangeEnd   float64
	servoAngleMin    int64
	servoAngleMax    int64
	reversed         bool
}

func newGenericService(ctx context.Context, deps resource.Dependencies, rawConf resource.Config, logger logging.Logger) (resource.Resource, error) {
	conf, err := resource.NativeConfig[*Config](rawConf)
	if err != nil {
		return nil, err
	}

	return NewGenericService(ctx, deps, rawConf.ResourceName(), conf, logger)
}

func NewGenericService(ctx context.Context, deps resource.Dependencies, name resource.Name, conf *Config, logger logging.Logger) (resource.Resource, error) {
	cancelCtx, cancelFunc := context.WithCancel(context.Background())

	// Apply defaults for optional fields
	servoAngleMin := int64(0)
	if conf.ServoAngleMin != nil {
		servoAngleMin = *conf.ServoAngleMin
	}

	servoAngleMax := int64(180)
	if conf.ServoAngleMax != nil {
		servoAngleMax = *conf.ServoAngleMax
	}

	reversed := false
	if conf.Reversed != nil {
		reversed = *conf.Reversed
	}

	// Initialize dependencies
	// Be sure to add these imports:
	// servo "go.viam.com/rdk/components/servo"
	// sensor "go.viam.com/rdk/components/sensor"

	servoDep, err := servo.FromProvider(deps, conf.Servo)
	if err != nil { return nil, err }
	sensorDep, err := sensor.FromProvider(deps, conf.Sensor)
	if err != nil { return nil, err }

	service := &genericService{
		name:       name,
		logger:     logger,
		cfg:        conf,
		cancelCtx:  cancelCtx,
		cancelFunc: cancelFunc,
      
		servo:            servoDep,
		sensor:           sensorDep,
	
        sensorRangeStart: conf.SensorRangeStart,
		sensorRangeEnd:   conf.SensorRangeEnd,
		servoAngleMin:    servoAngleMin,
		servoAngleMax:    servoAngleMax,
		reversed:         reversed,
	}
	return service, nil
}

func (s *genericService) Name() resource.Name {
	return s.name
}

func (s *genericService) DoCommand(ctx context.Context, cmd map[string]interface{}) (map[string]interface{}, error) {
	readings, _ := s.sensor.Readings(ctx, nil)
	value, ok := readings["distance"].(float64)
	if !ok {
		return nil, fmt.Errorf("sensor reading 'distance' must be a float64")
	}

	t := (value - s.sensorRangeStart) / (s.sensorRangeEnd - s.sensorRangeStart)
	if t < 0 { t = 0 } else if t > 1 { t = 1 }
	if s.reversed { t = 1 - t }

	angle := float64(s.servoAngleMin) + t*(float64(s.servoAngleMax)-float64(s.servoAngleMin))
	return map[string]interface{}{"servo_angle_deg": angle}, s.servo.Move(ctx, uint32(angle), nil)
}

func (s *genericService) Close(context.Context) error {
	// Put close code here
	s.cancelFunc()
	return nil
}
