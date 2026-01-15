from typing import ClassVar, Final, Mapping, Optional, Sequence, Tuple

from typing_extensions import Self
from viam.proto.app.robot import ComponentConfig
from viam.proto.common import ResourceName
from viam.resource.base import ResourceBase
from viam.resource.easy_resource import EasyResource
from viam.resource.types import Model, ModelFamily
from viam.services.generic import *
from viam.utils import ValueTypes
from viam.utils import struct_to_dict
from viam.components.servo import Servo
from viam.components.sensor import Sensor
from viam.logging import getLogger

LOGGER = getLogger(__name__)

class GenericService(Generic, EasyResource):
    # To enable debug-level logging, either run viam-server with the --debug option,
    # or configure your resource/machine to display debug logs.
    MODEL: ClassVar[Model] = Model(ModelFamily("michaellee1019", "inline-help-example-python"), "generic-service")


    @classmethod
    def new(
        cls, config: ComponentConfig, dependencies: Mapping[ResourceName, ResourceBase]
    ) -> Self:
        attrs = struct_to_dict(config.attributes)
        
        self = cls(config.name)
        
        # Required
        self.sensor_range_start = float(attrs.get("sensor_range_start"))
        self.sensor_range_end = float(attrs.get("sensor_range_end"))
        servo_name = attrs.get("servo")
        sensor_name = attrs.get("sensor")
        
        # Optional with defaults
        self.servo_angle_min = float(attrs.get("servo_angle_min", 0))
        self.servo_angle_max = float(attrs.get("servo_angle_max", 180))
        self.reversed = attrs.get("reversed", False)
        
        # Resolve dependencies
        # Be sure add these imports:
        # from viam.components.servo import Servo
        # from viam.components.sensor import Sensor
        self.servo = dependencies[Servo.get_resource_name(servo_name)]
        self.sensor = dependencies[Sensor.get_resource_name(sensor_name)]
        
        return self

    @classmethod
    def validate_config(
        cls, config: ComponentConfig
    ) -> Tuple[Sequence[str], Sequence[str]]:
        # Convert protobuf Struct -> plain dict of Python types
        # Be sure add this import:
        # from viam.utils import struct_to_dict
        attrs = struct_to_dict(config.attributes)

        # sensor_range_start
        sensor_range_start = attrs.get("sensor_range_start")
        if sensor_range_start is None or not isinstance(sensor_range_start, (int, float)):
            raise ValueError(
        "attribute 'sensor_range_start' is required and must be an int or float value"
        )

        # sensor_range_end
        sensor_range_end = attrs.get("sensor_range_end")

        if sensor_range_end is None or not isinstance(sensor_range_end, (int, float)):
            raise ValueError(
        "attribute 'sensor_range_end' is required and must be an int or float value"
        )
        
        required_deps: List[str] = []

        # servo
        servo_name = attrs.get("servo")
        if not isinstance(servo_name, str) or not servo_name:
            raise ValueError("attribute 'servo' (non-empty string) is required")
        required_deps.append(servo_name)

        # sensor
        sensor_name = attrs.get("sensor")
        if not isinstance(sensor_name, str) or not sensor_name:
            raise ValueError("attribute 'sensor' (non-empty string) is required")
        required_deps.append(sensor_name)

        # No optional deps for now
        return required_deps, []

    async def do_command(
        self,
        command: Mapping[str, ValueTypes],
        *,
        timeout: Optional[float] = None,
        **kwargs
    ) -> Mapping[str, ValueTypes]:
        value = next(iter((await self.sensor.get_readings()).values()))

        t = (value - self.sensor_range_start) / (self.sensor_range_end - self.sensor_range_start)
        t = max(0.0, min(1.0, 1.0 - t if self.reversed else t))

        angle = self.servo_angle_min + t * (self.servo_angle_max - self.servo_angle_min)
        await self.servo.move(int(angle))

        return {"servo_angle_deg": angle}
