# CHANGELOG

+ 2026.11.23.mr91993

[Dish] New dish and battery LED status for the new mini dish

```
EVENT_REASON_UT_ALERT_BATTERY_POWER_UNDER_PERCENT
EVENT_REASON_UT_ALERT_BATTERY_FULLY_CHARGED
EVENT_REASON_UT_ALERT_BATTERY_LOSS_OF_EXT_POWER_AUTO_OFF
```

`GetDishBattery`

```go
type DishBatteryResponse struct {
	state                  protoimpl.MessageState                                        `protogen:"open.v1"`
	BatteryPresent         bool                                                          `protobuf:"varint,1,opt,name=battery_present,json=batteryPresent,proto3" json:"battery_present,omitempty"`
	BringupState           mini2_battery_bringup_state.Mini2BatteryBringupState_AutoEnum `protobuf:"varint,2,opt,name=bringup_state,json=bringupState,proto3,enum=SpaceX.API.Telemetron.Public.Integrations.Mini2BatteryBringupState_AutoEnum" json:"bringup_state,omitempty"`
	OvervoltageFault       bool                                                          `protobuf:"varint,3,opt,name=overvoltage_fault,json=overvoltageFault,proto3" json:"overvoltage_fault,omitempty"`
	PackGroundShort        bool                                                          `protobuf:"varint,4,opt,name=pack_ground_short,json=packGroundShort,proto3" json:"pack_ground_short,omitempty"`
	Batfet                 int32                                                         `protobuf:"varint,5,opt,name=batfet,proto3" json:"batfet,omitempty"`
	SafetyAlert            uint32                                                        `protobuf:"varint,6,opt,name=safety_alert,json=safetyAlert,proto3" json:"safety_alert,omitempty"`
	SafetyStatus           uint32                                                        `protobuf:"varint,7,opt,name=safety_status,json=safetyStatus,proto3" json:"safety_status,omitempty"`
	PermanentFailureAlert  uint32                                                        `protobuf:"varint,8,opt,name=permanent_failure_alert,json=permanentFailureAlert,proto3" json:"permanent_failure_alert,omitempty"`
	PermanentFailureStatus uint32                                                        `protobuf:"varint,9,opt,name=permanent_failure_status,json=permanentFailureStatus,proto3" json:"permanent_failure_status,omitempty"`
	I2CErrors              int32                                                         `protobuf:"varint,10,opt,name=i2c_errors,json=i2cErrors,proto3" json:"i2c_errors,omitempty"`
	PackVoltageV           float64                                                       `protobuf:"fixed64,11,opt,name=pack_voltage_v,json=packVoltageV,proto3" json:"pack_voltage_v,omitempty"`
	StateOfCharge          uint32                                                        `protobuf:"varint,12,opt,name=state_of_charge,json=stateOfCharge,proto3" json:"state_of_charge,omitempty"`
	IsCharging             bool                                                          `protobuf:"varint,13,opt,name=is_charging,json=isCharging,proto3" json:"is_charging,omitempty"`
	ChargeCurrentA         float64                                                       `protobuf:"fixed64,14,opt,name=charge_current_a,json=chargeCurrentA,proto3" json:"charge_current_a,omitempty"`
	BatteryTemperatureC    float64                                                       `protobuf:"fixed64,15,opt,name=battery_temperature_c,json=batteryTemperatureC,proto3" json:"battery_temperature_c,omitempty"`
	SerialHigh             uint64                                                        `protobuf:"varint,16,opt,name=serial_high,json=serialHigh,proto3" json:"serial_high,omitempty"`
	SerialLow              uint64                                                        `protobuf:"varint,17,opt,name=serial_low,json=serialLow,proto3" json:"serial_low,omitempty"`
	unknownFields          protoimpl.UnknownFields
	sizeCache              protoimpl.SizeCache
}
```

Battery bringup state

```go
const (
	Mini2BatteryBringupState_mini2_battery_bringup_idle              Mini2BatteryBringupState_AutoEnum = 0
	Mini2BatteryBringupState_mini2_battery_bringup_conn_fault_check  Mini2BatteryBringupState_AutoEnum = 1
	Mini2BatteryBringupState_mini2_battery_bringup_wakeup            Mini2BatteryBringupState_AutoEnum = 2
	Mini2BatteryBringupState_mini2_battery_bringup_enable_output_fet Mini2BatteryBringupState_AutoEnum = 3
	Mini2BatteryBringupState_mini2_battery_bringup_health_check      Mini2BatteryBringupState_AutoEnum = 4
	Mini2BatteryBringupState_mini2_battery_bringup_running           Mini2BatteryBringupState_AutoEnum = 5
	Mini2BatteryBringupState_mini2_battery_bringup_shutting_down     Mini2BatteryBringupState_AutoEnum = 6
	Mini2BatteryBringupState_mini2_battery_bringup_shutdown          Mini2BatteryBringupState_AutoEnum = 7
	Mini2BatteryBringupState_mini2_battery_bringup_faulted           Mini2BatteryBringupState_AutoEnum = 8
	Mini2BatteryBringupState_mini2_battery_bringup_connector_faulted Mini2BatteryBringupState_AutoEnum = 9
)
```

Battery LED state

```go
const (
	Mini2BatteryLedState_unknown          Mini2BatteryLedState_AutoEnum = 0
	Mini2BatteryLedState_off              Mini2BatteryLedState_AutoEnum = 1
	Mini2BatteryLedState_soc_1            Mini2BatteryLedState_AutoEnum = 2
	Mini2BatteryLedState_soc_2            Mini2BatteryLedState_AutoEnum = 3
	Mini2BatteryLedState_soc_3            Mini2BatteryLedState_AutoEnum = 4
	Mini2BatteryLedState_soc_4            Mini2BatteryLedState_AutoEnum = 5
	Mini2BatteryLedState_soc_5            Mini2BatteryLedState_AutoEnum = 6
	Mini2BatteryLedState_charging_1       Mini2BatteryLedState_AutoEnum = 7
	Mini2BatteryLedState_charging_2       Mini2BatteryLedState_AutoEnum = 8
	Mini2BatteryLedState_charging_3       Mini2BatteryLedState_AutoEnum = 9
	Mini2BatteryLedState_charging_4       Mini2BatteryLedState_AutoEnum = 10
	Mini2BatteryLedState_charging_5       Mini2BatteryLedState_AutoEnum = 11
	Mini2BatteryLedState_error_solid      Mini2BatteryLedState_AutoEnum = 12
	Mini2BatteryLedState_error_flashing   Mini2BatteryLedState_AutoEnum = 13
	Mini2BatteryLedState_solid_white      Mini2BatteryLedState_AutoEnum = 14
	Mini2BatteryLedState_boot_pingpong    Mini2BatteryLedState_AutoEnum = 15
	Mini2BatteryLedState_low_soc_flashing Mini2BatteryLedState_AutoEnum = 16
)
```

Dish LED state

```go
const (
	Mini2DishLedState_unknown         Mini2DishLedState_AutoEnum = 0
	Mini2DishLedState_off             Mini2DishLedState_AutoEnum = 1
	Mini2DishLedState_solid_white     Mini2DishLedState_AutoEnum = 2
	Mini2DishLedState_breathing_white Mini2DishLedState_AutoEnum = 3
	Mini2DishLedState_flashing_white  Mini2DishLedState_AutoEnum = 4
	Mini2DishLedState_solid_red       Mini2DishLedState_AutoEnum = 5
	Mini2DishLedState_flashing_red    Mini2DishLedState_AutoEnum = 6
	Mini2DishLedState_violet          Mini2DishLedState_AutoEnum = 7
	Mini2DishLedState_boot            Mini2DishLedState_AutoEnum = 8
	Mini2DishLedState_count           Mini2DishLedState_AutoEnum = 9
)
```


[Wi-Fi] `Hotspot20Domain`


+ 2026.11.18.mr91617.1

[Dish] New event reason related to the battery powered mini dish

```
		"EVENT_REASON_UT_ALERT_USBC_ATTACHED_MOISTURE_FAULT":   57,
		"EVENT_REASON_UT_ALERT_USBC_UNATTACHED_MOISTURE_FAULT": 58,
```

[Dish] `Request_RestartControl` is removed.

[Dish] New `Request_DishSetAutoOff`, likely related to the battery powered mini dish.

[Dish] `dish_power_source` replaced by `user_power_source`.

```
enum AutoEnum {
    unknown = 0;
    usbc = 1;
    battery = 2;
    usbc_and_battery = 3;
  }
```

[Dish] New `BatteryUtInsufficientPowerRfIdleActive`.


[Dish] New `MapValid` in `get_status`. It is true when the obstruction map is fully converged. False when obstruction map is (manually) cleared.

```
    "obstructionStats": {
      "validS": 70894,
      "avgProlongedObstructionIntervalS": "NaN",
      "patchesValid": 4971,
      "mapValid": true
    },
```

vs (with `-emit-defaults` in grpcurl)

```
    "obstructionStats": {
      "fractionObstructed": 0,
      "validS": 25,
      "currentlyObstructed": false,
      "avgProlongedObstructionDurationS": 0,
      "avgProlongedObstructionIntervalS": "NaN",
      "avgProlongedObstructionValid": false,
      "timeObstructed": 0,
      "patchesValid": 22,
      "mapValid": false
    },
```

[Dish] Auto poweroff feature for the battery powered mini dish.

```
type DishSetAutoOffRequest struct {
	state                               protoimpl.MessageState `protogen:"open.v1"`
	LossOfExtPowerAutoOffEnabled        bool                   `protobuf:"varint,1,opt,name=loss_of_ext_power_auto_off_enabled,json=lossOfExtPowerAutoOffEnabled,proto3" json:"loss_of_ext_power_auto_off_enabled,omitempty"`
	LossOfExtPowerAutoOffTimeoutSeconds uint32                 `protobuf:"varint,2,opt,name=loss_of_ext_power_auto_off_timeout_seconds,json=lossOfExtPowerAutoOffTimeoutSeconds,proto3" json:"loss_of_ext_power_auto_off_timeout_seconds,omitempty"`
	NoBurstAutoOffEnabled               bool                   `protobuf:"varint,3,opt,name=no_burst_auto_off_enabled,json=noBurstAutoOffEnabled,proto3" json:"no_burst_auto_off_enabled,omitempty"`
	NoBurstAutoOffTimeoutSeconds        uint32                 `protobuf:"varint,4,opt,name=no_burst_auto_off_timeout_seconds,json=noBurstAutoOffTimeoutSeconds,proto3" json:"no_burst_auto_off_timeout_seconds,omitempty"`
	unknownFields                       protoimpl.UnknownFields
	sizeCache                           protoimpl.SizeCache
}
```

[Wi-Fi] 2.4 GHz vs 5 GHz channel steering related?

```
    SteerSuccessRate                    *wrapperspb.FloatValue  `protobuf:"bytes,216,opt,name=steer_success_rate,json=steerSuccessRate,proto3" json:"steer_success_rate,omitempty"`
	SteerFailAndDissocRate              *wrapperspb.FloatValue  `protobuf:"bytes,217,opt,name=steer_fail_and_dissoc_rate,json=steerFailAndDissocRate,proto3" json:"steer_fail_and_dissoc_rate,omitempty"`
	SteerFailNoDissocRate               *wrapperspb.FloatValue  `protobuf:"bytes,218,opt,name=steer_fail_no_dissoc_rate,json=steerFailNoDissocRate,proto3" json:"steer_fail_no_dissoc_rate,omitempty"`
```

+ 2026.10.29.mr90217.1

[Dish] A lot of update related to the new Mini 2 dish with built-in battery.

New reboot reason `REBOOT_REASON_BUTTON_POWER_OFF`, `REBOOT_REASON_MCU_BUTTON_POWER_OFF`.

`power_consumption_w` in `get_history` in addition to `power_in`.

`temperature_c` in `DishBatteryStats`.

New dish config:

```
  bool loss_of_ext_power_auto_off_enabled = 10;
  bool apply_loss_of_ext_power_auto_off_enabled = 10001;
  bool no_burst_auto_off_enabled = 11;
  bool apply_no_burst_auto_off_enabled = 11001;
  uint32 loss_of_ext_power_auto_off_timeout_seconds = 12;
  bool apply_loss_of_ext_power_auto_off_timeout_seconds = 12001;
  uint32 no_burst_auto_off_timeout_seconds = 13;
  bool apply_no_burst_auto_off_timeout_seconds = 13001;
```

```
enum PowerSource {
  POWER_SOURCE_UNKNOWN = 0;
  USBC = 1;
  BATTERY = 2;
}
```

[Dish] Tenant role related to the "community host" program? https://starlink.com/community-host

```
  enum MultiTenantRole {
    MULTI_TENANT_ROLE_NONE = 0;
    MULTI_TENANT_ROLE_HOST = 1;
    MULTI_TENANT_ROLE_TENANT = 2;
  }

  .SpaceX.API.Device.WifiConfig.MultiTenantRole multi_tenant_role = 1121;
  bool apply_multi_tenant_role = 1122;
  repeated string tenant_router_ids = 1123;
  bool apply_tenant_router_ids = 1124;
```

+ 2026.10.09.mr88722.2

[Dish] New protobuf definitions for battery powered mini dish

```
"EVENT_REASON_UT_ALERT_BATTERY_NEAR_TEMP_SHUTDOWN",
"EVENT_REASON_UT_ALERT_BATTERY_TEMP_CHARGING_DISABLED",
"EVENT_REASON_UT_ALERT_BATTERY_TEMP_CHARGING_CAPPED",
```

```
"REBOOT_REASON_BATTERY_LOSS_OF_EXT_POWER_AUTO_OFF",
"REBOOT_REASON_BATTERY_NO_BURST_AUTO_OFF",
```

`USBC_AND_BATTERY` is removed from power source definition, only the following are kept:

```
"POWER_SOURCE_UNKNOWN",
"USBC",
"BATTERY",
```

`DishBatteryStats`

```
	StateOfCharge       uint32  `protobuf:"varint,1,opt,name=state_of_charge,json=stateOfCharge,proto3" json:"state_of_charge,omitempty"`
	IsCharging          bool    `protobuf:"varint,2,opt,name=is_charging,json=isCharging,proto3" json:"is_charging,omitempty"`
	BatteryAttached     bool    `protobuf:"varint,4,opt,name=battery_attached,json=batteryAttached,proto3" json:"battery_attached,omitempty"`
	PowerW              float32 `protobuf:"fixed32,5,opt,name=power_w,json=powerW,proto3" json:"power_w,omitempty"`
	TimeToChargeMinutes uint32  `protobuf:"varint,6,opt,name=time_to_charge_minutes,json=timeToChargeMinutes,proto3" json:"time_to_charge_minutes,omitempty"`
	TimeToEmptyMinutes  uint32  `protobuf:"varint,7,opt,name=time_to_empty_minutes,json=timeToEmptyMinutes,proto3" json:"time_to_empty_minutes,omitempty"`
```

`PowerSourceStats`


```
	PowerSources []PowerSource     `protobuf:"varint,1,rep,packed,name=power_sources,json=powerSources,proto3,enum=SpaceX.API.Device.PowerSource" json:"power_sources,omitempty"`
	BatteryStats *DishBatteryStats `protobuf:"bytes,2,opt,name=battery_stats,json=batteryStats,proto3" json:"battery_stats,omitempty"`
	UsbcStats    *DishUsbcStats    `protobuf:"bytes,3,opt,name=usbc_stats,json=usbcStats,proto3" json:"usbc_stats,omitempty"`
```


`DishUsbcStats`

```
	PowerW         float32 `protobuf:"fixed32,1,opt,name=power_w,json=powerW,proto3" json:"power_w,omitempty"`
	MaxPowerW      float32 `protobuf:"fixed32,2,opt,name=max_power_w,json=maxPowerW,proto3" json:"max_power_w,omitempty"`
	SourceDetected bool    `protobuf:"varint,3,opt,name=source_detected,json=sourceDetected,proto3" json:"source_detected,omitempty"`
	SinkDetected   bool    `protobuf:"varint,4,opt,name=sink_detected,json=sinkDetected,proto3" json:"sink_detected,omitempty"`
```

`UsbDevice`

```
Bus          uint32 `protobuf:"varint,1,opt,name=bus,proto3" json:"bus,omitempty"`
Parent       uint32 `protobuf:"varint,2,opt,name=parent,proto3" json:"parent,omitempty"`
Port         uint32 `protobuf:"varint,3,opt,name=port,proto3" json:"port,omitempty"`
DevNum       uint32 `protobuf:"varint,4,opt,name=dev_num,json=devNum,proto3" json:"dev_num,omitempty"`
Speed        uint32 `protobuf:"varint,5,opt,name=speed,proto3" json:"speed,omitempty"`
Vendor       string `protobuf:"bytes,6,opt,name=vendor,proto3" json:"vendor,omitempty"`
ProdId       string `protobuf:"bytes,7,opt,name=prod_id,json=prodId,proto3" json:"prod_id,omitempty"`
Rev          string `protobuf:"bytes,8,opt,name=rev,proto3" json:"rev,omitempty"`
Manufacturer string `protobuf:"bytes,9,opt,name=manufacturer,proto3" json:"manufacturer,omitempty"`
Product      string `protobuf:"bytes,10,opt,name=product,proto3" json:"product,omitempty"`
Serial       string `protobuf:"bytes,11,opt,name=serial,proto3" json:"serial,omitempty"`
MaxPower     string `protobuf:"bytes,12,opt,name=max_power,json=maxPower,proto3" json:"max_power,omitempty"`
Active       bool   `protobuf:"varint,13,opt,name=active,proto3" json:"active,omitempty"`
```

[Dish] `DishGetDiagnosticsResponse_PERIPHERAL`

[Dish] `InactiveAntiRollbackVersion`

+ 2026.09.24.mr87636.5

[Dish] New ToggleMode

```go
type GetToggleModeResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	CurrentNetwork uint32 `protobuf:"varint,1,opt,name=current_network,json=currentNetwork,proto3" json:"current_network,omitempty"`
	AllowedNetwork uint32 `protobuf:"varint,2,opt,name=allowed_network,json=allowedNetwork,proto3" json:"allowed_network,omitempty"`
}
```

```proto
message GetToggleModeResponse {
  uint32 current_network = 1;
  uint32 allowed_network = 2;
}

```

+ 2026.09.18.mr87170.1

[Dish] New reboot reason `REBOOT_REASON_BATTERY_AUTO_OFF` for the upcoming new mini dish with internal battery.

[WiFi] New `snr` field for WiFi clients.

+ 2026.08.31.cr85832.51577

[Dish] New reboot reason `REBOOT_REASON_MINI2_AUTO_OFF`

+ 2026.08.26.mr85524

[Dish] New disablement code: `OUTSIDE_HOME_REGION`

+ 2026.08.26.cr85524

[Dish] New `signalQuality` field in dish `get_status`.

+ 2026.08.17.mr84795

[Router] Public IPv4 address in Router `get_status` output.

+ 2026.08.05.cr83926

[Dish] New reason for reboot

```
REBOOT_REASON_HARD_POWER_DOWN = 100;
REBOOT_REASON_ERROR_FILE_MISSING = 200;
REBOOT_REASON_ERROR_CRC_MISMATCH = 201;
REBOOT_REASON_ERROR_EDR_TIMEOUT = 202;
REBOOT_REASON_ERROR_UNSUPPORTED_VERSION = 203;
REBOOT_REASON_ERROR_BOOT_COUNT_MISMATCH = 204;
```

+ 2026.07.24.mr83021

[WiFi] `Request_WifiStartTraceroute`

```go
type WifiStartTracerouteRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Target   string                 `protobuf:"bytes,1,opt,name=target,proto3" json:"target,omitempty"`
	IpFamily WifiTracerouteIpFamily `protobuf:"varint,2,opt,name=ip_family,json=ipFamily,proto3,enum=SpaceX.API.Device.WifiTracerouteIpFamily" json:"ip_family,omitempty"`
}


type WifiTracerouteStatus struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	State            WifiTracerouteState    `protobuf:"varint,1,opt,name=state,proto3,enum=SpaceX.API.Device.WifiTracerouteState" json:"state,omitempty"`
	Target           string                 `protobuf:"bytes,2,opt,name=target,proto3" json:"target,omitempty"`
	TargetIp         string                 `protobuf:"bytes,3,opt,name=target_ip,json=targetIp,proto3" json:"target_ip,omitempty"`
	Hops             []*WifiTracerouteHop   `protobuf:"bytes,4,rep,name=hops,proto3" json:"hops,omitempty"`
	DurationS        float32                `protobuf:"fixed32,5,opt,name=duration_s,json=durationS,proto3" json:"duration_s,omitempty"`
	ResolvedIpFamily WifiTracerouteIpFamily `protobuf:"varint,6,opt,name=resolved_ip_family,json=resolvedIpFamily,proto3,enum=SpaceX.API.Device.WifiTracerouteIpFamily" json:"resolved_ip_family,omitempty"`
}


type WifiTracerouteState int32

const (
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_IDLE                         WifiTracerouteState = 0
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_RUNNING                      WifiTracerouteState = 1
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_COMPLETED_TARGET_REACHED     WifiTracerouteState = 2
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_COMPLETED_TARGET_NOT_REACHED WifiTracerouteState = 3
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_EXEC_FAILED                  WifiTracerouteState = 4
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_TIMED_OUT                    WifiTracerouteState = 5
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_OUTPUT_TOO_LARGE             WifiTracerouteState = 6
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_INTERNAL_ERROR               WifiTracerouteState = 7
	WifiTracerouteState_WIFI_TRACEROUTE_STATE_INTERRUPTED                  WifiTracerouteState = 8
)
```

But it seems it returns permission denied

```
$ grpcurl -plaintext -d "{\"wifi_start_traceroute\":{\"target\": \"1.1.1.1\"}}" 192.168.1.1:9000 SpaceX.API.Device.Device/Handle
ERROR:
  Code: PermissionDenied
  Message: Permission denied
```

[WiFi] Diffsrv support? New members in `StarlinkRouterClients`

```protobuf
  .google.protobuf.UInt32Value tx_wmm_voice_bytes = 180;
  .google.protobuf.UInt32Value tx_wmm_video_bytes = 181;
  .google.protobuf.UInt32Value tx_wmm_best_effort_bytes = 182;
  .google.protobuf.UInt32Value tx_wmm_background_bytes = 183;
  .google.protobuf.UInt32Value rx_wmm_voice_bytes = 184;
  .google.protobuf.UInt32Value rx_wmm_video_bytes = 185;
  .google.protobuf.UInt32Value rx_wmm_best_effort_bytes = 186;
  .google.protobuf.UInt32Value rx_wmm_background_bytes = 187;
  .google.protobuf.UInt32Value rx_wmm_voice_bytes_failed = 188;
  .google.protobuf.UInt32Value rx_wmm_video_bytes_failed = 189;
  .google.protobuf.UInt32Value rx_wmm_best_effort_bytes_failed = 190;
  .google.protobuf.UInt32Value rx_wmm_background_bytes_failed = 191;

 ...

  .google.protobuf.UInt32Value link_2ghz_tx_wmm_voice_bytes = 192;
  .google.protobuf.UInt32Value link_2ghz_tx_wmm_video_bytes = 193;
  .google.protobuf.UInt32Value link_2ghz_tx_wmm_best_effort_bytes = 194;
  .google.protobuf.UInt32Value link_2ghz_tx_wmm_background_bytes = 195;
  .google.protobuf.UInt32Value link_2ghz_rx_wmm_voice_bytes = 196;
  .google.protobuf.UInt32Value link_2ghz_rx_wmm_video_bytes = 197;
  .google.protobuf.UInt32Value link_2ghz_rx_wmm_best_effort_bytes = 198;
  .google.protobuf.UInt32Value link_2ghz_rx_wmm_background_bytes = 199;
  .google.protobuf.UInt32Value link_2ghz_rx_wmm_voice_bytes_failed = 200;
  .google.protobuf.UInt32Value link_2ghz_rx_wmm_video_bytes_failed = 201;
  .google.protobuf.UInt32Value link_2ghz_rx_wmm_best_effort_bytes_failed = 202;
  .google.protobuf.UInt32Value link_2ghz_rx_wmm_background_bytes_failed = 203;

...

  .google.protobuf.UInt32Value link_5ghz_tx_wmm_voice_bytes = 204;
  .google.protobuf.UInt32Value link_5ghz_tx_wmm_video_bytes = 205;
  .google.protobuf.UInt32Value link_5ghz_tx_wmm_best_effort_bytes = 206;
  .google.protobuf.UInt32Value link_5ghz_tx_wmm_background_bytes = 207;
  .google.protobuf.UInt32Value link_5ghz_rx_wmm_voice_bytes = 208;
  .google.protobuf.UInt32Value link_5ghz_rx_wmm_video_bytes = 209;
  .google.protobuf.UInt32Value link_5ghz_rx_wmm_best_effort_bytes = 210;
  .google.protobuf.UInt32Value link_5ghz_rx_wmm_background_bytes = 211;
  .google.protobuf.UInt32Value link_5ghz_rx_wmm_voice_bytes_failed = 212;
  .google.protobuf.UInt32Value link_5ghz_rx_wmm_video_bytes_failed = 213;
  .google.protobuf.UInt32Value link_5ghz_rx_wmm_best_effort_bytes_failed = 214;
  .google.protobuf.UInt32Value link_5ghz_rx_wmm_background_bytes_failed = 215;
```

`StarlinkRouterClients` likely is for remote telemetry to starlink.com, local status can be obtained with `wifi_get_clients` or `get_status`, e.g.,

```
grpcurl -emit-defaults -plaintext -d {\"get_status\":{}} 192.168.1.1:9000 SpaceX.API.Device.Device/Handle
```

but on router version `2026.07.23.mr82306` it seems these values are not properly populated yet, e.g.,

```
        "rxStats": {
          "bytes": "725869",
          "countErrors": "0",
          "nss": 2,
          "mcs": 5,
          "bandwidth": 20,
          "guardNs": 800,
          "rateMbps": 137,
          "airtimeFractionLast1s": 0,
          "sampledPackets": 0,
          "sampledPacketsRetried": 0,
          "sampledPacketsDropped": 0,
          "phyMode": 8,
          "rateMbpsLast30s": 0,
          "rateMbpsLast15s": 137,
          "rateMbpsLast1mAvg": 60.72,
          "throughputMbpsLast1mAvg": 0.06,
          "throughputMbpsLast15sAvg": 0.599611,
          "wmmVoiceBytes": 0,
          "wmmVideoBytes": 0,
          "wmmBestEffortBytes": 0,
          "wmmBackgroundBytes": 0,
          "wmmVoiceBytesFailed": 0,
          "wmmVideoBytesFailed": 0,
          "wmmBestEffortBytesFailed": 0,
          "wmmBackgroundBytesFailed": 0
        },
        "txStats": {
          "bytes": "92978",
          "successBytes": "0",
          "nss": 1,
          "mcs": 8,
          "bandwidth": 20,
          "guardNs": 400,
          "rateMbps": 175,
          "airtimeFractionLast1s": 0,
          "phyMode": 8,
          "rateMbpsLast30s": 103.72727,
          "rateMbpsLast15s": 157.11111,
          "throughputMbpsLast15sAvg": 0.059575185,
          "wmmVoiceBytes": 0,
          "wmmVideoBytes": 0,
          "wmmBestEffortBytes": 0,
          "wmmBackgroundBytes": 0
        },
```

+ 2026.07.06.mr81950

[Dish] `GetToggleMode` (what is this?)

```golang
type ToggleModeRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	ModeId uint32 `protobuf:"varint,1,opt,name=mode_id,json=modeId,proto3" json:"mode_id,omitempty"`
}

type ToggleModeResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	DisplayMsg string `protobuf:"bytes,1,opt,name=display_msg,json=displayMsg,proto3" json:"display_msg,omitempty"`
}
```

[WiFi] New `WifiClient_PhyMode` for 802.11 PHY modes

```golang
type WifiClient_PhyMode int32

const (
	WifiClient_PHY_MODE_CCK          WifiClient_PhyMode = 0
	WifiClient_PHY_MODE_OFDM         WifiClient_PhyMode = 1
	WifiClient_PHY_MODE_HTMIX        WifiClient_PhyMode = 2
	WifiClient_PHY_MODE_HTGREENFIELD WifiClient_PhyMode = 3
	WifiClient_PHY_MODE_VHT          WifiClient_PhyMode = 4
	WifiClient_PHY_MODE_HE           WifiClient_PhyMode = 5
	WifiClient_PHY_MODE_HE_SU        WifiClient_PhyMode = 8
	WifiClient_PHY_MODE_HE_24G       WifiClient_PhyMode = 7
	WifiClient_PHY_MODE_HE_5G        WifiClient_PhyMode = 6
	WifiClient_PHY_MODE_HE_EXT_SU    WifiClient_PhyMode = 9
	WifiClient_PHY_MODE_HE_TRIG      WifiClient_PhyMode = 10
	WifiClient_PHY_MODE_HE_MU        WifiClient_PhyMode = 11
	WifiClient_PHY_MODE_EHT          WifiClient_PhyMode = 12
	WifiClient_PHY_MODE_UNKNOWN      WifiClient_PhyMode = 255
)
```

+ 2026.06.12.mr81164

[WiFi] New event type `EventReason_EVENT_REASON_ROUTER_WAN_ETH_DOWN_FDIR`.

[Dish] `TreatAsMetered` option in dish `get_status`

```golang
TreatAsMetered                     bool                                   `protobuf:"varint,1056,opt,name=treat_as_metered,json=treatAsMetered,proto3" json:"treat_as_metered,omitempty"`
```

[Dish] `UseMtls` option in `DishStartTestModeServerRequest`.

[WiFi] `Radios_2GhzPreamblePuncturingBitmap`, `Radios_5GhzPreamblePuncturingBitmap` in `StarlinkRoutersHourlyMetricsV2`.

[WiFi] `DnsForwardsTruncated`, `DnsForwardsTcpFallback` in `StarlinkRoutersHourlyMetricsV2`.

+ 2026.06.02.cr80873

[WiFi] `SelfNeighborReportBssList` with type `[]*NeighborReportBasicServiceSet` in `WifiMeshStatus`

```go
type NeighborReportBasicServiceSet struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Bssid            string `protobuf:"bytes,1,opt,name=bssid,proto3" json:"bssid,omitempty"`
	Ssid             string `protobuf:"bytes,2,opt,name=ssid,proto3" json:"ssid,omitempty"`
	IfaceName        string `protobuf:"bytes,3,opt,name=iface_name,json=ifaceName,proto3" json:"iface_name,omitempty"`
	BssidInformation uint32 `protobuf:"varint,5,opt,name=bssid_information,json=bssidInformation,proto3" json:"bssid_information,omitempty"`
	RegulatoryClass  uint32 `protobuf:"varint,6,opt,name=regulatory_class,json=regulatoryClass,proto3" json:"regulatory_class,omitempty"`
	ChannelNumber    uint32 `protobuf:"varint,7,opt,name=channel_number,json=channelNumber,proto3" json:"channel_number,omitempty"`
	PhyType          uint32 `protobuf:"varint,8,opt,name=phy_type,json=phyType,proto3" json:"phy_type,omitempty"`
	// Deprecated: Marked as deprecated in spacex_api/device/wifi_util.proto.
	SelfNeighborReportElement string `protobuf:"bytes,4,opt,name=self_neighbor_report_element,json=selfNeighborReportElement,proto3" json:"self_neighbor_report_element,omitempty"`
}
```

+ 2026.05.26.mr80668

[WiFi] `WirelessBand`

```go
type WifiNetworkInterface_WirelessLink struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Band      WirelessBand `protobuf:"varint,1,opt,name=band,proto3,enum=SpaceX.API.Device.WirelessBand" json:"band,omitempty"`
	Channel   uint32       `protobuf:"varint,2,opt,name=channel,proto3" json:"channel,omitempty"`
	Bandwidth uint32       `protobuf:"varint,3,opt,name=bandwidth,proto3" json:"bandwidth,omitempty"`
}

type WirelessBand int32

const (
	WirelessBand_RF_UNKNOWN WirelessBand = 0
	WirelessBand_RF_2GHZ    WirelessBand = 1
	WirelessBand_RF_5GHZ    WirelessBand = 2
)
```

It might appear in the `get_network_interfaces` gRPC call for the router

```
grpcurl -plaintext -d {\"get_network_interfaces\":{}} 192.168.1.1:9000 SpaceX.API.Device.Device/Handle
```

[Dish] A `UserDebugModeEnabled` flag, although no user-side debug request seems feasible.

[Dish] New `pntFilterConvergenceState` in dish's `get_status` response,

```go
type AttitudeEstimationState int32

const (
	AttitudeEstimationState_FILTER_RESET       AttitudeEstimationState = 0
	AttitudeEstimationState_FILTER_UNCONVERGED AttitudeEstimationState = 1
	AttitudeEstimationState_FILTER_CONVERGED   AttitudeEstimationState = 2
	AttitudeEstimationState_FILTER_FAULTED     AttitudeEstimationState = 3
	AttitudeEstimationState_FILTER_INVALID     AttitudeEstimationState = 4
)
```

e.g.,

```json
    "gpsStats": {
      "gpsValid": true,
      "gpsSats": 17,
      "pntFilterConvergenceState": "FILTER_CONVERGED"
    },
```

Even though GPS access is disabled on regular subscriptions except for priority plans.

```
grpcurl -plaintext -d {\"get_location\":{}} 192.168.100.1:9200 SpaceX.API.Device.Device/Handle
ERROR:
  Code: PermissionDenied
  Message: Failed to get location: Disabled due to policy
```

+ 2026.05.13.mr80201.46492

[WiFi] `Link` status

```
  message Link {
    string link_address = 1;
    .SpaceX.API.Device.WifiClient.Interface band = 2;
    float signal_strength = 3;
    .SpaceX.API.Device.WifiClient.RxStats rx_stats = 4;
    .SpaceX.API.Device.WifiClient.TxStats tx_stats = 5;
  }
```

+ 2026.05.11.mr80032.1

[WiFi] `Active` in `WifiClient`

+ 2026.05.07.mr79787

[Dish] New `DishBatteryStats`, `PowerSource`, `NatFlag`

```
message DishBatteryStats {
  uint32 state_of_charge = 1;
  bool is_charging = 2;
  .SpaceX.API.Device.PowerSource power_source = 3;
}
```

```
enum PowerSource {
  POWER_SOURCE_UNKNOWN = 0;
  USBC = 1;
  BATTERY = 2;
  USBC_AND_BATTERY = 3;
}
```

```
enum NatFlag {
  NAT_UNKNOWN = 0;
  NAT_DISABLED = 1;
  NAT_ENABLED = 2;
}
```

+ 2026.04.10.mr77882.1

[WiFi] `throughput_mbps_last_15s_avg`

+ 2026.04.03.mr77363

[Dish] New event reason `EVENT_REASON_OUTAGE_INHIBIT_RF`, `EVENT_REASON_ROUTER_MESH_BACKHAUL_FLAPPING`.

[Router] Speed test stats new members: `UploadBytesProcessed`, `DownloadBytesProcessed`, `DurationS`. https://github.com/clarkzjw/starlink-grpc-golang/blob/813d4d49e8b084e0b2352df122a5743e3ac6a016/pkg/spacex.com/api/device/device.pb.go#L4752

+ 2026.03.18.mr76237.4

[WiFi] New `Device_Id` in `UXEvent` of `WifiMeshStatus`.

+ 2026.03.08.mr75503

[Dish] New outage type `INHIBIT_RF`.

+ 2026.03.03.cr75126

[WiFi] New `EVENT_REASON_ROUTER_LAN_ETH_LOW_SPEED` event type.

+ 2026.02.23.mr74543

[Dish] New `AccountShard_ACCOUNT_SHARD_STARSHIELD`, `Request_ZtlmQuery`, `Request_DishStartTestModeServer`

```go
const (
	AccountShard_ACCOUNT_SHARD_UNKNOWN    AccountShard = 0
	AccountShard_ACCOUNT_SHARD_DEFAULT    AccountShard = 1
	AccountShard_ACCOUNT_SHARD_INDIA      AccountShard = 2
	AccountShard_ACCOUNT_SHARD_STARSHIELD AccountShard = 3
)
```

```go
type Request_DishStartTestModeServer struct {
	DishStartTestModeServer *DishStartTestModeServerRequest `protobuf:"bytes,2028,opt,name=dish_start_test_mode_server,json=dishStartTestModeServer,proto3,oneof"`
}

type DishStartTestModeServerRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	SetEnabled bool `protobuf:"varint,1,opt,name=set_enabled,json=setEnabled,proto3" json:"set_enabled,omitempty"`
}
```

[WiFi] New `WifiConfig_Network_GeofenceAction`

```go
type WifiConfig_Network_GeofenceAction int32

const (
	WifiConfig_Network_NONE                             WifiConfig_Network_GeofenceAction = 0
	WifiConfig_Network_DISABLE_RADIOS_AND_BLOCK_TRAFFIC WifiConfig_Network_GeofenceAction = 1
	WifiConfig_Network_BLOCK_TRAFFIC                    WifiConfig_Network_GeofenceAction = 2
)
```

+ 2026.02.15.mr73994

[WiFi] New event type `EVENT_REASON_CLIENT_EXCESSIVE_NETWORK_CONNECTIONS`.

+ 2026.02.04.mr73255

[WiFi] New event type `EVENT_REASON_ROUTER_HIGH_OVERLAPPING_BSS`.

+ 2026.01.27.mr72667

[Dish] Add `get_gnss_measurement`

+ 2026.01.26.mr72609

[WiFi] New event type `EVENT_REASON_MESH_BACKHAUL_LOW_PHY`

+ 2026.01.20.mr72187

[WiFi] Add deprecated event type `EventReason_EVENT_REASON_ROUTER_MESH_CONNECTION_CHANGING`

+ 2026.01.06.mr71316

[WiFi] New event type `EVENT_REASON_ROUTER_MESH_CONNECTION_CHANGING`

+ 2026.01.02.mr71031

[Dish] New event log reason `EVENT_REASON_CLIENT_SWITCHING_BAND`, `EVENT_REASON_CLIENT_SWITCHING_UPSTREAM_MAC`.

+ 2025.12.16.cr69973.1.36938

[Dish] New rate limit reason `LOW_SPEED_POLICY_LIMIT`

+ 2025.12.10.cr69536

[WiFi] Added `CaptiveState`

+ 2025.11.18.mr68053 / 29376b93-156e-4a37-bea5-94811eca1b3d.uterm_manifest.release

[WiFi] New `hardwareIndex` for router

```proto
enum HardwareIndex {
  UNKNOWN_HARDWARE_INDEX = 0;
  ROUTER_GEN_1 = 1010;
  ROUTER_GEN_2 = 1020;
  ROUTER_MINI_COHOUSED_1 = 1021;
  ROUTER_BLOCK_2_OR_3 = 1022;
  ROUTER_GEN_3 = 1030;
  ROUTER_BLOCK_4 = 1031;
  ROUTER_BLOCK_4P1 = 1032;
  ROUTER_MINI_1 = 1040;
}
```

[Router] New router history metrics

```proto
  .google.protobuf.FloatValue speedtest_tcp_8_download_mean_tcp_connect_time = 812;
  .google.protobuf.FloatValue speedtest_tcp_8_upload_mean_tcp_connect_time = 813;
  repeated string speedtest_tcp_8_download_cf_ray_headers = 814;
  repeated string speedtest_tcp_8_upload_cf_ray_headers = 815;
  .google.protobuf.FloatValue speedtest_tcp_1_download_mean_tcp_connect_time = 816;
  .google.protobuf.FloatValue speedtest_tcp_1_upload_mean_tcp_connect_time = 817;
  repeated string speedtest_tcp_1_download_cf_ray_headers = 818;
  repeated string speedtest_tcp_1_upload_cf_ray_headers = 819;
```

[Router] New event type

```proto
  EVENT_REASON_ROUTER_UT_CONNECTED_TO_LAN = 41;
  EVENT_REASON_CLIENT_RECONNECTING_OFTEN = 42;
```

+ 2025.10.28.mr66547.1 / 4974dbd9-8356-4e01-8cc6-b9625e7effca.uterm_manifest.release

[Dish] New event `EVENT_REASON_ROUTER_DISH_PING_DROP`

+ 2025.10.20.mr66046 / 9173f179-9196-427d-96b7-9aeb3e2dc177.uterm_manifest.release

[WiFi] `ConfigCustomDnsDisabled`

+ 2025.10.12.mr65517 / 9ed42b06-1000-4a8a-91e7-b64a48fb8727.uterm_manifest.release

[Dish] `GNC_NO_ACCEL` is renamed to `GNC_GPS`.

+ 2025.10.02.mr64889 / f7622e71-ae9f-4da3-a8d8-11578503cfc4.uterm_manifest.release

[Router] New event types:

```
EventReason_EVENT_REASON_ROUTER_CONNTRACK_FULL                EventReason = 39
```

[WiFi] `CalibrationPartitionsState`

```golang
type CalibrationPartitionsState int32

const (
	CalibrationPartitionsState_CALIBRATION_PARTITIONS_STATE_UNSPECIFIED        CalibrationPartitionsState = 0
	CalibrationPartitionsState_CALIBRATION_PARTITIONS_STATE_ABSENT_BOTH_SIDES  CalibrationPartitionsState = 1
	CalibrationPartitionsState_CALIBRATION_PARTITIONS_STATE_CONTENTS_EQUAL     CalibrationPartitionsState = 2
	CalibrationPartitionsState_CALIBRATION_PARTITIONS_STATE_CONTENTS_NOT_EQUAL CalibrationPartitionsState = 3
	CalibrationPartitionsState_CALIBRATION_PARTITIONS_STATE_COMPARISON_FAILED  CalibrationPartitionsState = 4
)
```

+ 2025.09.27.mr64561.1 / 684ce06d-f645-468c-987c-cb403ede63d6.uterm_manifest.release

[Router] New event types:

```
EventReason_EVENT_REASON_ROUTER_SET_CUSTOM_DNS_DISALLOWED     EventReason = 34
EventReason_EVENT_REASON_ROUTER_SET_CUSTOM_DNS_ALLOWED        EventReason = 35
EventReason_EVENT_REASON_ROUTER_MAX_WIRELESS_CLIENTS          EventReason = 36
EventReason_EVENT_REASON_ROUTER_MAX_5GHIGH_WIRELESS_CLIENTS   EventReason = 37
EventReason_EVENT_REASON_ROUTER_MESH_TOPOLOGY_CHANGING_OFTEN  EventReason = 38
```

[Dish] New `Request_DishInhibitRf`.

+ 2025.09.18.mr63904

[Router] New event related to router:

```
"EVENT_REASON_ROUTER_DHCP_SERVER_FAIL_TO_START",
"EVENT_REASON_ROUTER_DHCP_SERVER_EXHAUSTED",
"EVENT_REASON_ROUTER_DNS_IPV4_SERVER_FAIL_TO_START",
"EVENT_REASON_ROUTER_DNS_IPV6_SERVER_FAIL_TO_START",
```

+ 2025.09.11.mr63477 / 59d10f2f-c6d8-4288-8967-2177f6393bfb.uterm_manifest.release

[Dish] New event type for routers: `EventReason_EVENT_REASON_ROUTER_POP_IPV4_PING_DROP`, `EventReason_EVENT_REASON_ROUTER_POP_IPV6_PING_DROP`, `EventReason_EVENT_REASON_ROUTER_LAN_ETH_HIGH_PACKET_LOSS`, `EventReason_EVENT_REASON_ROUTER_WAN_ETH_HIGH_PACKET_LOSS`.

+ 2025.09.06.cr63138 / 8fe5ec2a-213c-4f87-9c9d-48c1eef2515e.uterm_catapult_manifest.release

[Dish] 'AccountShard'

```golang
var (
	AccountShard_name = map[int32]string{
		0: "ACCOUNT_SHARD_UNKNOWN",
		1: "ACCOUNT_SHARD_DEFAULT",
		2: "ACCOUNT_SHARD_INDIA",
	}

	AccountShard_value = map[string]int32{
		"ACCOUNT_SHARD_UNKNOWN": 0,
		"ACCOUNT_SHARD_DEFAULT": 1,
		"ACCOUNT_SHARD_INDIA":   2,
	}
)
```

[Dish] New event type: `EVENT_REASON_UT_ALERT_RAIN_SNR_PERSISTENTLY_LOW`, `EVENT_REASON_UT_ALERT_ETH_NO_LINK`, `EVENT_REASON_UT_ALERT_ETH_SLOW_LINK`, `EVENT_REASON_UT_ALERT_ETH_SLOW_LINK_100`, `EVENT_REASON_ROUTER_PUBLIC_IPV4_CHANGE`.

+ 2025.08.27.mr62507 / 71adf5d6-b673-4331-a1c8-7391da391553.uterm_manifest.release

[WiFi] New `ConfigNetworksUser`, `CustomDnsDisabled`.

+ 2025.08.20.mr62034 / 0e9ddc8e-632e-4a4f-b401-f9ee99b5886b.uterm_manifest.release

[Dish] New user type `CLOUD_INDIA`.

[Dish] New event type `EventReason_EVENT_REASON_ROUTER_REBOOT_CONFIG_UPDATE`.

+ 2025.08.11.mr61518 / 437e1900-55a8-4735-8e83-cc4c35f47913.uterm_manifest.release

[Dish] New outage reason: `EVENT_REASON_OUTAGE_SKY_SEARCH`

+ 2025.08.04.mr61059.1 / d5155a2c-6294-4bef-a2dc-f654525e1139.uterm_manifest.release

[Dish] `NoEthernetLink` in `get_status` response.

+ 2025.07.15.mr59754 /abb9b5cd-1119-4a59-8ac1-a33329f24f25.uterm_catapult_manifest.release

[Dish] `ut_pop_link_report.proto` is renamed to `rate_limit_reason.proto`.

+ 2025.07.13.mr59602 / a412d633-acff-403b-b6b4-f302afd7d8ed.uterm_catapult_manifest.release

[Dish] `PositionSource_name` is updated.

+ 2025.07.06.mr59126 / cf9dd3a3-86fe-49a9-bc7f-f0d79fd7943b.uterm_manifest.release

[Dish] `EventLog` has `CurrentTimestampNs`, and more detailed event log reasons.

+ 2025.06.24.mr58346 / 0cc8587b-a219-43f6-8cad-25595b9f8c42.uterm_manifest.release

[Dish] `HorizontalSpeedMps`, `VerticalSpeedMps` in `get_location` response, https://github.com/clarkzjw/starlink-grpc-golang/blob/e703318740d295d40b9edd616adc9bc8b4ec9f1e/pkg/spacex.com/api/device/device.pb.go#L5834-L5844

```json
{
  "status": {},
  "apiVersion": "37",
  "getLocation": {
    "lla": {
      "lat": xxx,
      "lon": xxx,
      "alt": 69.0700000000409
    },
    "source": "GPS",
    "horizontalSpeedMps": 0.09999944380382213,
    "verticalSpeedMps": 0.00033352500089441436
  }
}
```

+ 2025.06.21.cr58170 / cbd69107-7c08-4b7a-8bac-7f23b554ce72.uterm_manifest.release

[WiFi] `DisableSandboxFailOpen`, `ApplyDisableSandboxFailOpen`.

+  2025.06.10.mr57444.1/ a0bf4f01-56d9-4b65-9af4-ba44d9017d65.uterm_manifest.release

[Dish] `EventSeverity`, `EventReason`, `EventLog` in `get_history`

```golang
const (
	EventSeverity_EVENT_SEVERITY_UNKNOWN  EventSeverity = 0
	EventSeverity_EVENT_SEVERITY_WARNING  EventSeverity = 1
	EventSeverity_EVENT_SEVERITY_CAUTION  EventSeverity = 2
	EventSeverity_EVENT_SEVERITY_ADVISORY EventSeverity = 3
)

const (
	EventReason_EVENT_REASON_UNKNOWN                         EventReason = 0
	EventReason_EVENT_REASON_OUTAGE_UNKNOWN                  EventReason = 1
	EventReason_EVENT_REASON_OUTAGE_BOOTING                  EventReason = 2
	EventReason_EVENT_REASON_OUTAGE_STOWED                   EventReason = 3
	EventReason_EVENT_REASON_OUTAGE_THERMAL_SHUTDOWN         EventReason = 4
	EventReason_EVENT_REASON_OUTAGE_NO_SCHEDULE              EventReason = 5
	EventReason_EVENT_REASON_OUTAGE_NO_SATS                  EventReason = 6
	EventReason_EVENT_REASON_OUTAGE_OBSTRUCTED               EventReason = 7
	EventReason_EVENT_REASON_OUTAGE_NO_DOWNLINK              EventReason = 8
	EventReason_EVENT_REASON_OUTAGE_NO_PINGS                 EventReason = 9
	EventReason_EVENT_REASON_OUTAGE_SLEEPING                 EventReason = 10
	EventReason_EVENT_REASON_OUTAGE_MOVING_WHILE_NOT_ALLOWED EventReason = 11
)
```

example `get_history` response

```json
"eventLog": {
      "events": [
        {
          "severity": "EVENT_SEVERITY_WARNING",
          "reason": "EVENT_REASON_OUTAGE_BOOTING",
          "startTimestampNs": "1750418127869017684",
          "durationNs": "35311427707"
        },
        {
          "severity": "EVENT_SEVERITY_WARNING",
          "reason": "EVENT_REASON_OUTAGE_NO_SCHEDULE",
          "startTimestampNs": "1750418163240453980",
          "durationNs": "21519966328"
        },
        {
          "severity": "EVENT_SEVERITY_WARNING",
          "reason": "EVENT_REASON_OUTAGE_NO_PINGS",
          "startTimestampNs": "1750418184800459377",
          "durationNs": "8220083775"
        },
        {
          "severity": "EVENT_SEVERITY_WARNING",
          "reason": "EVENT_REASON_OUTAGE_NO_PINGS",
          "startTimestampNs": "1750427113300454549",
          "durationNs": "840028204"
        }
      ],
      "startTimestampNs": "1750418150269492992"
    }
  }
```

+ 2025.06.10.cr57444.1 / 113b54db-3eba-402c-9464-2ac40f08bab4.uterm_manifest.release

[Dish] New `BLOCKED_AREA` disablement code, and `REPEATER_UNTRUSTED_FDIR` boot reason.

+ 2025.06.03.mr56985 / 89c80a37-97db-4b91-a4f8-ba05369fd3d1.uterm_manifest.release

[WiFi] `WiredMeshNotUsingWanIface`, `ClientVlanFirst` in `WanStarlinkRouterPair`.

+ 2025.05.18.mr55915 / b255f9f4-3d9d-471c-a9ba-16149de5d478.uterm_manifest.release

[Dish] New `Request_DishAviationTest`

Request is defined as:

```golang
type DishAviationTestRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	ThermalDemandFraction      float32                          `protobuf:"fixed32,1,opt,name=thermal_demand_fraction,json=thermalDemandFraction,proto3" json:"thermal_demand_fraction,omitempty"`
	ApplyThermalDemandFraction bool                             `protobuf:"varint,2,opt,name=apply_thermal_demand_fraction,json=applyThermalDemandFraction,proto3" json:"apply_thermal_demand_fraction,omitempty"`
	EthSpeed                   DishAviationTestRequest_EthSpeed `protobuf:"varint,3,opt,name=eth_speed,json=ethSpeed,proto3,enum=SpaceX.API.Device.DishAviationTestRequest_EthSpeed" json:"eth_speed,omitempty"`
	ApplyEthSpeed              bool                             `protobuf:"varint,4,opt,name=apply_eth_speed,json=applyEthSpeed,proto3" json:"apply_eth_speed,omitempty"`
	EthAmplitudeRegisters      uint32                           `protobuf:"varint,5,opt,name=eth_amplitude_registers,json=ethAmplitudeRegisters,proto3" json:"eth_amplitude_registers,omitempty"`
	ApplyEthAmplitudeRegisters bool                             `protobuf:"varint,6,opt,name=apply_eth_amplitude_registers,json=applyEthAmplitudeRegisters,proto3" json:"apply_eth_amplitude_registers,omitempty"`
}
```

`DishAviationTestRequest_EthSpeed` is defined as:

```golang
type DishAviationTestRequest_EthSpeed int32

const (
	DishAviationTestRequest_ETH_SPEED_100_MBPS  DishAviationTestRequest_EthSpeed = 0
	DishAviationTestRequest_ETH_SPEED_1000_MBPS DishAviationTestRequest_EthSpeed = 1
)

// Enum value maps for DishAviationTestRequest_EthSpeed.
var (
	DishAviationTestRequest_EthSpeed_name = map[int32]string{
		0: "ETH_SPEED_100_MBPS",
		1: "ETH_SPEED_1000_MBPS",
	}
	DishAviationTestRequest_EthSpeed_value = map[string]int32{
		"ETH_SPEED_100_MBPS":  0,
		"ETH_SPEED_1000_MBPS": 1,
	}
)
```

Response is current empty:

```golang
type DishAviationTestResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
}
```

[Dish] Two more possible alerts in `get_status` response:

```golang
DishWaterDetected          bool `protobuf:"varint,20,opt,name=dish_water_detected,json=dishWaterDetected,proto3" json:"dish_water_detected,omitempty"`
RouterWaterDetected        bool `protobuf:"varint,21,opt,name=router_water_detected,json=routerWaterDetected,proto3" json:"router_water_detected,omitempty"`
```



+ 2025.05.15.cr55718 / acced5ef-ab18-4f52-98ba-d0c232895cb6.uterm_manifest.release

A few proto files have been renamed from `spacex/api` to `spacex_api`.

```
spacex/api/common/status/status.proto
spacex_api/device/command.proto
spacex_api/device/common.proto
spacex_api/device/device.proto
spacex_api/device/dish_config.proto
spacex_api/device/dish.proto
spacex_api/device/rssi_scan.proto
spacex_api/device/services/unlock/service.proto
spacex_api/device/transceiver.proto
spacex_api/device/wifi_config.proto
spacex_api/device/wifi.proto
spacex_api/device/wifi_util.proto
spacex/api/satellites/network/ut_disablement_codes.proto
spacex/api/telemetron/public/common/time.proto
spacex/api/telemetron/public/integrations/ut_pop_link_report.proto
```

+ 2025.05.08.mr55289 / 4aa5e4be-7b7b-42ab-ac33-993b3ef1183a.uterm_manifest.release

[Dish] New `ned2dishQuaternion` in `get_status`

```
type Quaternion struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	QScalar float32 `protobuf:"fixed32,1,opt,name=q_scalar,json=qScalar,proto3" json:"q_scalar,omitempty"`
	QX      float32 `protobuf:"fixed32,2,opt,name=q_x,json=qX,proto3" json:"q_x,omitempty"`
	QY      float32 `protobuf:"fixed32,3,opt,name=q_y,json=qY,proto3" json:"q_y,omitempty"`
	QZ      float32 `protobuf:"fixed32,4,opt,name=q_z,json=qZ,proto3" json:"q_z,omitempty"`
}
```

[Dish] Possible `downstreamRouters` in `get_status`, e.g.,

```
  "downstreamRouters": {
      "Router-0100000000000000xxxx": {
        "lastSeen": "1747292896928698453"
      }
    },
```

+ 2025.04.29.mr54648.2 / 022173f2-f284-4b31-a438-47718a77e227.uterm_manifest.release

[Dish] New `ScheduleReboot` in `UpdateRequest`.

+ 2025.04.20.mr54040 / adee186d-0c2f-4dc7-a3bd-db1e7ae17766.uterm_manifest.release

[Dish] `DlBandwidthRestrictedReason` and `UlBandwidthRestrictedReason` in `get_status` response.

[Dish] New `DishApsStats`:

```golang
type DishApsStats struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	AppVersion            uint64  `protobuf:"varint,2,opt,name=app_version,json=appVersion,proto3" json:"app_version,omitempty"`
	BootVersion           uint64  `protobuf:"varint,3,opt,name=boot_version,json=bootVersion,proto3" json:"boot_version,omitempty"`
	RomVersion            uint64  `protobuf:"varint,4,opt,name=rom_version,json=romVersion,proto3" json:"rom_version,omitempty"`
	Uptime                int64   `protobuf:"varint,5,opt,name=uptime,proto3" json:"uptime,omitempty"`
	DishPower             float32 `protobuf:"fixed32,6,opt,name=dish_power,json=dishPower,proto3" json:"dish_power,omitempty"`
	ForceDevSignedAllowed bool    `protobuf:"varint,7,opt,name=force_dev_signed_allowed,json=forceDevSignedAllowed,proto3" json:"force_dev_signed_allowed,omitempty"`
	DebugPortLocked       bool    `protobuf:"varint,8,opt,name=debug_port_locked,json=debugPortLocked,proto3" json:"debug_port_locked,omitempty"`
	BoardRev              int32   `protobuf:"varint,9,opt,name=board_rev,json=boardRev,proto3" json:"board_rev,omitempty"`
}
```

+ 2025.04.08.mr53207.1 / 9e5d61d9-e441-43a4-907a-46577dbea7ce.uterm_manifest.release

[Dish] `Response_SetPerVehicleConfig`, related to dishes with mobility?

+ 2025.04.08.cr53207 / 05de8289-7bcc-476b-ad62-8cf8cc2a73fe.uterm_manifest.release

[Dish] New `phyRxBeamSnrAvg` and `tCenter` in `get_status` response

+ 2025.03.25.mr52256.1 / b555d5d1-8198-451e-a546-8e732b39a52b.uterm_manifest.release

[Dish] New `HardwareSelfTestCodes` in `DishGetDiagnostics` Response, https://github.com/clarkzjw/starlink-grpc-golang/blob/master/pkg/spacex.com/api/device/device.pb.go#L356-L427

```golang
type DishGetDiagnosticsResponse_TestResultCode int32

const (
	DishGetDiagnosticsResponse_GENERAL           DishGetDiagnosticsResponse_TestResultCode = 0
	DishGetDiagnosticsResponse_BOOT_UP           DishGetDiagnosticsResponse_TestResultCode = 1
	DishGetDiagnosticsResponse_CPU_VOLTAGE       DishGetDiagnosticsResponse_TestResultCode = 2
	DishGetDiagnosticsResponse_DBF_AAP_CS        DishGetDiagnosticsResponse_TestResultCode = 3
	DishGetDiagnosticsResponse_DBF_NUM_FEMS      DishGetDiagnosticsResponse_TestResultCode = 4
	DishGetDiagnosticsResponse_DBF_READ_ERRORS   DishGetDiagnosticsResponse_TestResultCode = 5
	DishGetDiagnosticsResponse_DBF_T_DIE_0       DishGetDiagnosticsResponse_TestResultCode = 6
	DishGetDiagnosticsResponse_DBF_T_DIE_1       DishGetDiagnosticsResponse_TestResultCode = 7
	DishGetDiagnosticsResponse_DBF_T_DIE_0_VALID DishGetDiagnosticsResponse_TestResultCode = 8
	DishGetDiagnosticsResponse_DBF_T_DIE_1_VALID DishGetDiagnosticsResponse_TestResultCode = 9
	DishGetDiagnosticsResponse_ETH_PRIME         DishGetDiagnosticsResponse_TestResultCode = 10
	DishGetDiagnosticsResponse_EIRP              DishGetDiagnosticsResponse_TestResultCode = 11
	DishGetDiagnosticsResponse_FEM_CUT           DishGetDiagnosticsResponse_TestResultCode = 12
	DishGetDiagnosticsResponse_FUSE_AVS          DishGetDiagnosticsResponse_TestResultCode = 13
	DishGetDiagnosticsResponse_GPS               DishGetDiagnosticsResponse_TestResultCode = 14
	DishGetDiagnosticsResponse_IMU               DishGetDiagnosticsResponse_TestResultCode = 15
	DishGetDiagnosticsResponse_PHY               DishGetDiagnosticsResponse_TestResultCode = 16
	DishGetDiagnosticsResponse_SCP_ERROR         DishGetDiagnosticsResponse_TestResultCode = 17
	DishGetDiagnosticsResponse_TEMPERATURE       DishGetDiagnosticsResponse_TestResultCode = 18
	DishGetDiagnosticsResponse_VTSENS            DishGetDiagnosticsResponse_TestResultCode = 19
)
```

+ 2025.03.20.mr51925.1 / edc8b999-05f4-4dd2-99d6-53e0fbb6c3f0.uterm_manifest.release

[Dish] New `DisablementCode`: `MOVING_TOO_FAST_FOR_POLICY`.

+ 2025.03.09.mr51189 / bb84b35f-5718-4348-a5f7-06df03048731.uterm_manifest.release

[Wi-Fi] Added `WifiConfig_StaticRoute`.

+ 2025.03.02.mr50739 / a19b04ea-de59-4809-acd1-d8cd40e9a2e5.uterm_manifest.release

[Dish] Possible `DlBandwidthRestrictedReason` and `UlBandwidthRestrictedReason` values in `get_status` response.

```golang
// Enum value maps for RateLimitReason.
var (
	RateLimitReason_name = map[int32]string{
		0: "UNKNOWN",
		1: "NO_LIMIT",
		2: "POLICY_LIMIT",
		3: "USER_CUSTOM_LIMIT",
		5: "OVERAGE_LIMIT",
	}
	RateLimitReason_value = map[string]int32{
		"UNKNOWN":           0,
		"NO_LIMIT":          1,
		"POLICY_LIMIT":      2,
		"USER_CUSTOM_LIMIT": 3,
		"OVERAGE_LIMIT":     5,
	}
)
```

[Wi-Fi] `OnlyOverflightBlocked` and `OfflineNetworksDisabled` in `WifiAlerts`.

[Wi-Fi] New `DisableWhenOffline` option for `WifiConfig_Network`.

+ 2025.02.09.cr49354.1.18167 / 2bea9726-0752-4b7b-98d5-f5edeaecbce8.uterm_manifest.release

[Dish] `Request_GetGoroutineStackTraces` is removed, as well as `RebootScheduledUtcTime`.

+ 2025.02.18.mr49904 / b1a8e2de-0c8b-42fd-a607-77492f3ddff7.uterm_manifest.release

[Dish] Added `Request_GetGoroutineStackTraces`, but it seems it is internal or unimplemented, https://github.com/clarkzjw/starlink-grpc-golang/commit/5d47e368685b19a9fbc83656e8bf606b7d4632c7

+ 2025.02.05.mr49087 / d1223ab6-7fb9-490d-affc-dea80a6be413.uterm_manifest.release

[Wi-Fi] `DishDisablementCode` in `WifiGetStatusResponse`.

+ 2025.01.22.mr48363 / 79a168dc-3961-4b23-9697-b6eda232af4d.uterm_manifest.release

[Wi-Fi] Minor WiFi updates: https://github.com/clarkzjw/starlink-grpc-golang/commit/ff01422593efcbcbbc0c8739169a3e9f812a83a4

+ 2025.01.14.mr48087.1 / 461310f4-7bb6-43e5-8607-15f480713604.uterm_manifest.release

[Wi-Fi] `UnbridgedEthPorts` and `ApplyUnbridgedEthPorts` in `WifiConfig`. https://github.com/clarkzjw/starlink-grpc-golang/commit/a1eb95e2820bae11893e211321e0b303fcc59de3

+ 2025.01.10.mr47961.1 / 7046351c-be8d-4f57-a475-7c0485a04ee8.uterm_manifest.release

[Wi-Fi] `UnixTimestampNs` in `WifiClientSandboxRequest`

+ 2025.01.10.cr47961.1 / 92220b6b-7815-4477-ac69-22e3a0b02e20.uterm_manifest.release

[Wi-Fi] [`ConfigHttpsContentHostingEnabled`](https://github.com/clarkzjw/starlink-grpc-golang/commit/0bc26348e4db54b8785dd5dd189d258d927fff8f)

+ 2024.12.28.mr47554.3 / 729bfb05-8e38-4857-9092-cb2d6955b5d7.uterm_manifest.release

[Dish] `INVALID_COUNTRY` was removed from dish Disablement Code

[Wi-Fi] `SecsSinceLastPublicIpv4Change` is added to `WifiGetStatusResponse`.

[Wi-Fi] `PopIpv4PingDropRateLast_15S`, `PopIpv6PingDropRateLast_15S`, `GoogleIpv4PingDropRateLast_15S`, `GoogleIpv6PingDropRateLast_15S`, `CloudflareIpv4PingDropRateLast_15S`, `CloudflareIpv6PingDropRateLast_15S`, `DnsResolverDropRate` in `WifiGetHistoryResponse`.

```golang
type WifiGetHistoryResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Current                            uint64                                                `protobuf:"varint,1,opt,name=current,proto3" json:"current,omitempty"`
	PingDropRate                       []float32                                             `protobuf:"fixed32,1001,rep,packed,name=ping_drop_rate,json=pingDropRate,proto3" json:"ping_drop_rate,omitempty"`
	PingLatencyMs                      []float32                                             `protobuf:"fixed32,1002,rep,packed,name=ping_latency_ms,json=pingLatencyMs,proto3" json:"ping_latency_ms,omitempty"`
	CurrentIndex_15S                   uint64                                                `protobuf:"varint,2,opt,name=current_index_15s,json=currentIndex15s,proto3" json:"current_index_15s,omitempty"`
	PopIpv4PingDropRateLast_15S        []float32                                             `protobuf:"fixed32,1003,rep,packed,name=pop_ipv4_ping_drop_rate_last_15s,json=popIpv4PingDropRateLast15s,proto3" json:"pop_ipv4_ping_drop_rate_last_15s,omitempty"`
	PopIpv6PingDropRateLast_15S        []float32                                             `protobuf:"fixed32,1004,rep,packed,name=pop_ipv6_ping_drop_rate_last_15s,json=popIpv6PingDropRateLast15s,proto3" json:"pop_ipv6_ping_drop_rate_last_15s,omitempty"`
	GoogleIpv4PingDropRateLast_15S     []float32                                             `protobuf:"fixed32,1005,rep,packed,name=google_ipv4_ping_drop_rate_last_15s,json=googleIpv4PingDropRateLast15s,proto3" json:"google_ipv4_ping_drop_rate_last_15s,omitempty"`
	GoogleIpv6PingDropRateLast_15S     []float32                                             `protobuf:"fixed32,1006,rep,packed,name=google_ipv6_ping_drop_rate_last_15s,json=googleIpv6PingDropRateLast15s,proto3" json:"google_ipv6_ping_drop_rate_last_15s,omitempty"`
	CloudflareIpv4PingDropRateLast_15S []float32                                             `protobuf:"fixed32,1007,rep,packed,name=cloudflare_ipv4_ping_drop_rate_last_15s,json=cloudflareIpv4PingDropRateLast15s,proto3" json:"cloudflare_ipv4_ping_drop_rate_last_15s,omitempty"`
	CloudflareIpv6PingDropRateLast_15S []float32                                             `protobuf:"fixed32,1008,rep,packed,name=cloudflare_ipv6_ping_drop_rate_last_15s,json=cloudflareIpv6PingDropRateLast15s,proto3" json:"cloudflare_ipv6_ping_drop_rate_last_15s,omitempty"`
	DnsResolverDropRate                map[string]*WifiGetHistoryResponse_DnsResolverHistory `protobuf:"bytes,1009,rep,name=dns_resolver_drop_rate,json=dnsResolverDropRate,proto3" json:"dns_resolver_drop_rate,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
}
```

+ 2024.12.17.mr47156.1 / 3b5ef5f2-dd64-4e29-a33b-3f6e46d060e3.uterm_manifest.release

[Dish] A `gpsTimeS` field is added to the output of `get_diagnostics`.

```
grpcurl -plaintext -d {\"get_diagnostics\":{}} 192.168.100.1:9200 SpaceX.API.Device.Device/Handle

{
  "apiVersion": "28",
  "dishGetDiagnostics": {
    "id": "ut01000000-00000000-xxxx",
    "hardwareVersion": "rev3_proto2",
    "softwareVersion": "2024.12.17.mr47156.1",
    "utcOffsetS": -28799,
    "alerts": {

    },
    "disablementCode": "OKAY",
    "hardwareSelfTest": "PASSED",
    "location": {
      "enabled": true,
      "latitude": xxxx,
      "longitude": xxxx,
      "altitudeMeters": xxxx,
      "uncertaintyMetersValid": true,
      "uncertaintyMeters": 5,
      "gpsTimeS": 1.4191529686605e+09
    },
    "alignmentStats": {

    }
  }
}
```

[Dish] Two additional optional values in the output of `get_status`.

```golang
IsMovingFastPersisted              bool                                   `protobuf:"varint,1042,opt,name=is_moving_fast_persisted,json=isMovingFastPersisted,proto3" json:"is_moving_fast_persisted,omitempty"`
UpsuStats                          *DishUpsuStats                         `protobuf:"bytes,1043,opt,name=upsu_stats,json=upsuStats,proto3" json:"upsu_stats,omitempty"`
```

where `DishUpsuStats` is defined as

```golang
type DishUpsuStats struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	AppVersion  uint64  `protobuf:"varint,2,opt,name=app_version,json=appVersion,proto3" json:"app_version,omitempty"`
	BootVersion uint64  `protobuf:"varint,3,opt,name=boot_version,json=bootVersion,proto3" json:"boot_version,omitempty"`
	RomVersion  uint64  `protobuf:"varint,4,opt,name=rom_version,json=romVersion,proto3" json:"rom_version,omitempty"`
	Uptime      int64   `protobuf:"varint,5,opt,name=uptime,proto3" json:"uptime,omitempty"`
	DishPower   float32 `protobuf:"fixed32,6,opt,name=dish_power,json=dishPower,proto3" json:"dish_power,omitempty"`
	RouterPower float32 `protobuf:"fixed32,7,opt,name=router_power,json=routerPower,proto3" json:"router_power,omitempty"`
}
```


+ 2024.12.12.mr46969.2 / 28279e47-2013-4102-8b09-3541b2000cfa.uterm_manifest.release

[Dish] A `PLCPortStats` and related structures are added.

```golang
type PLCPortStats_PortStatus int32

const (
	PLCPortStats_INACTIVE          PLCPortStats_PortStatus = 0
	PLCPortStats_CHARGING          PLCPortStats_PortStatus = 1
	PLCPortStats_DISCHARGING       PLCPortStats_PortStatus = 2
	PLCPortStats_MOISTURE_DETECTED PLCPortStats_PortStatus = 3
)

// Enum value maps for PLCPortStats_PortStatus.
var (
	PLCPortStats_PortStatus_name = map[int32]string{
		0: "INACTIVE",
		1: "CHARGING",
		2: "DISCHARGING",
		3: "MOISTURE_DETECTED",
	}
	PLCPortStats_PortStatus_value = map[string]int32{
		"INACTIVE":          0,
		"CHARGING":          1,
		"DISCHARGING":       2,
		"MOISTURE_DETECTED": 3,
	}
)
```

+ 2024.12.04.mr46620 / 99ed8940-eb65-42e7-80a6-b77b76ebccf3.uterm_manifest.release

[Dish] A new disablement code `UNSUPPORTED_VERSION` was added.

```golang
// Enum value maps for UtDisablementCode.
var (
	UtDisablementCode_name = map[int32]string{
		0:  "UNKNOWN_STATE",
		1:  "OKAY",
		2:  "NO_ACTIVE_ACCOUNT",
		3:  "TOO_FAR_FROM_SERVICE_ADDRESS",
		4:  "IN_OCEAN",
		5:  "INVALID_COUNTRY",
		6:  "BLOCKED_COUNTRY",
		7:  "DATA_OVERAGE_SANDBOX_POLICY",
		8:  "CELL_IS_DISABLED",
		10: "ROAM_RESTRICTED",
		11: "UNKNOWN_LOCATION",
		12: "ACCOUNT_DISABLED",
		13: "UNSUPPORTED_VERSION",
    }
```

+ 2024.11.25.mr46348.1 / abebf685-9154-4f4b-8fbf-19471ac93420.uterm_manifest.release

[Dish] Add `Stowed` status to `get_diagnostics`.

+ 2024.11.21.mr46196.1 / 98664e73-3b73-4b2f-a1a4-b0946a502e66.uterm_manifest.release

[Dish] Add `AlignmentStats` to `DishGetDiagnosticsResponse`

```
grpcurl -plaintext -d {\"get_diagnostics\":{}} 192.168.100.1:9200 SpaceX.API.Device.Device/Handle

{
  "apiVersion": "28",
  "dishGetDiagnostics": {
    "id": "ut01000000-00000000-[...]",
    "hardwareVersion": "rev3_proto2",
    "softwareVersion": "2024.11.21.mr46196.1",
    "utcOffsetS": -28799,
    "alerts": {

    },
    "disablementCode": "OKAY",
    "hardwareSelfTest": "PASSED",
    "location": {
      "enabled": true,
      "latitude": [...],
      "longitude": [...],
      "altitudeMeters": [...],
      "uncertaintyMetersValid": true,
      "uncertaintyMeters": 5
    },
    "alignmentStats": {

    }
  }
}
```

Although it's empty while `get_status` shows the correct `alignmentStats`:

```
[...]
    "alignmentStats": {
      "tiltAngleDeg": 27.518227,
      "boresightAzimuthDeg": -1.3881348,
      "boresightElevationDeg": 62.642834,
      "attitudeEstimationState": "FILTER_CONVERGED",
      "attitudeUncertaintyDeg": 0.48990536,
      "desiredBoresightAzimuthDeg": 0.019135801,
      "desiredBoresightElevationDeg": 62.995728
    },
[...]
```

+ 2024.10.30.mr45184.1 / 61290a56-7774-44a7-8520-197b2a6b524c.uterm_manifest.release

A bunch of WiFi updates since `2024.10.20.cr44742`.

+ 2024.10.20.cr44742 / d3c7648a-a112-4b7c-aefc-86d465e5377f.uterm_manifest.release

When compared with `2024.10.15.mr44519`, it seems it lacks the fields new in `2024.10.15.mr44519`.

Looks almost the same as `2024.10.13.mr44429`.

+ 2024.10.15.mr44519 / fb2c588e-a2de-4b97-bafb-9a64e2155f11.uterm_manifest.release

https://github.com/clarkzjw/starlink-grpc-golang/commit/75ec2a3115cdde9c91441578c79cc3783370f659

```
[Wi-Fi]

1. `VsnsVin` in `PoeStats`
2. `Alerts` in `WifiClient`
```

+ 2024.10.13.mr44429 / 6cc6306a-c5a6-4f78-934f-21f218dbbf47.uterm_manifest.release

https://github.com/clarkzjw/starlink-grpc-golang/commit/ba911c67e23c71a75c26f0b8d532e37e76e2a479

+ d96d1637-57b4-4bb2-950c-0d30c61a38ae.uterm_manifest.release

https://github.com/clarkzjw/starlink-grpc-golang/commit/082c1396fafc6da44eac96f1d10acd381007638a

+ 1a654eb0-56bc-4df9-a1f7-8627e1f4f9ce.uterm_manifest.release

https://github.com/clarkzjw/starlink-grpc-golang/commit/d2180255428dfbf615044bdb7e28cf6b7554e4f9

+ 37af8779-6499-4528-a5bd-8ab544a01acc.uterm_manifest.release

https://github.com/clarkzjw/starlink-grpc-golang/commit/5a80926b7265af504773ff66208c70cfed93bebb
