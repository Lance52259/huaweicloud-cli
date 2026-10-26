# ListComponentConfigurations

Obtain the component configuration list.

- Service: CAE (CAE)
- API Version: v1
- Request: `GET /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Environment-ID
    required    string    header    Environment ID.
    - To obtain an environment ID, see [Obtaining the Environment List](ListEnvironments.html) in CAE API Reference.
    - In the response, id under items indicates the environment ID.
  --X-Enterprise-Project-ID
    optional    string    header    Enterprise project ID.
    - When an environment is created, it will be bound with an enterprise project ID.
    - Enter 0 or up to 36 characters in UUID format with hyphens (-).
    - If this parameter is not specified or set to 0, resources in the default enterprise project are queried.
    
    > For details about how to obtain enterprise project IDs and enterprise project features, see [Enterprise Management User Guide](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0126101490.html).
  --application_id
    required    string    path    Application ID.
  --component_id
    required    string    path    Component ID.
  --displayMode
    optional    string    query    Display mode. Currently, only the latestEffective mode is supported. That is, only the last effective configuration is displayed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CAE ListComponentConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE ListComponentConfigurations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  },
  "query": {
    "displayMode": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CAE ListComponentConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  api_version
    string    API version. Fixed value: v1.
  kind
    string    API type. Fixed value: ComponentConfiguration.
  items.[N].data.spec.rds_id
    string    RDS instance ID.
    
    This parameter is returned when type under Configuration is set to rds.
  items.[N].data.spec.rds_db_name
    string    RDS database name.
    
    This parameter is returned when type under Configuration is set to rds.
  items.[N].data.spec.rds_address
    string    RDS database address.
    
    This parameter is returned when type under Configuration is set to rds.
  items.[N].data.spec.rds_username
    string    RDS database username.
    
    This parameter is returned when type under Configuration is set to rds.
  items.[N].data.spec.rds_password
    string    RDS database password.
    
    This parameter is returned when type under Configuration is set to rds.
  items.[N].data.spec.rds_port
    string    RDS database port.
    
    This parameter is returned when type under Configuration is set to rds.
  items.[N].data.spec.config_center_addr
    string    Address of the CSE configuration center.
    
    This parameter is returned when type under Configuration is set to cse.
  items.[N].data.spec.service_center_addr
    string    Address for service registry and discovery.
    
    This parameter is returned when type under Configuration is set to cse.
  items.[N].data.spec.cse_id
    string    CSE engine ID.
    
    This parameter is returned when type under Configuration is set to cse.
  items.[N].data.spec.envs.{*}
    string    Environment variable.
    Common environment variables:
    - TZ: time zone. For example, set Asia/Shanghai for GMT+08:00.
    - LANG: language.
  items.[N].data.spec.ip
    string    EIP, which is returned when no domain name is configured.
  items.[N].data.spec.items.[N].operator
    string    Configuration mode.
    - If the value of operator is empty, the full overwrite mode is used. Otherwise, the addition, deletion, and modification mode is used.
    - When the addition, deletion, and modification mode is used, the value of operator can be add, copy, modify, or delete, indicating to add, copy an element with a specified UID and add, modify, or delete an element, respectively.
    - When operator is set to copy, modify, or delete, the uid must not be empty and must exist in the configuration that takes effect last time.
    - When operator is set to copy or modify, if all fields except uid in the fields of the same level as operator are not set or left empty, or the list is empty, the value of the same field of the element specified by uid in the last effective configuration is retained. In addition, the operator values of all elements in the list, parent list, and child list must be empty or not empty.
  items.[N].data.spec.items.[N].uid
    string    UID of the access mode.
  items.[N].data.spec.items.[N].metadata.annotations.{*}
    string    Additional parameters.
    
    Assume that you need to use the weighted round robin algorithm for load balancing and disable health check. The configuration is as follows:
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  items.[N].data.spec.items.[N].type
    string    Access mode type.
  items.[N].data.spec.items.[N].domain_names.[N]
    array<string>    Domain name for private network access.
  items.[N].data.spec.items.[N].access_control.black.[N]
    array<string>    Blacklist array.
    - Each line must contain an IP address or a CIDR block and end with a line break.
    - You can add a maximum of 300 IP addresses or CIDR blocks to each IP address group.
  items.[N].data.spec.items.[N].access_control.white.[N]
    array<string>    Whitelist array.
    - Each line must contain an IP address or a CIDR block and end with a line break.
    - You can add a maximum of 300 IP addresses or CIDR blocks to each IP address group.
  items.[N].data.spec.items.[N].ports.[N].operator
    string    Configuration mode.
    - If the value of operator is empty, the full overwrite mode is used. Otherwise, the addition, deletion, and modification mode is used.
    - When the addition, deletion, and modification mode is used, the value of operator can be add, copy, modify, or delete, indicating to add, copy an element with a specified UID and add, modify, or delete an element, respectively.
    - When operator is set to copy, modify, or delete, the uid must not be empty and must exist in the configuration that takes effect last time.
    - When operator is set to copy or modify, if all fields except uid in the fields of the same level as operator are not set or left empty, or the list is empty, the value of the same field of the element specified by uid in the last effective configuration is retained. In addition, the operator values of all elements in the list, parent list, and child list must be empty or not empty.
  items.[N].data.spec.items.[N].ports.[N].uid
    string    UID of the port.
  items.[N].data.spec.items.[N].ports.[N].target_port
    integer    Listening port.
  items.[N].data.spec.items.[N].ports.[N].port
    integer    Access port.
  items.[N].data.spec.items.[N].ports.[N].protocol
    string    Protocol. Load balancing supports TCP, HTTP, and HTTPS while route configuration supports HTTP and HTTPS.
  items.[N].data.spec.items.[N].ports.[N].default_certificate
    string    Default certificate, which is configured when the access mode is set to Ingress and protocol is set to HTTPS. It will be used if SNI is not configured.
  items.[N].data.spec.items.[N].ports.[N].certificate
    string    Certificate.
  items.[N].data.spec.items.[N].ports.[N].policy
    string    Security policy.
  items.[N].data.spec.items.[N].ports.[N].paths.[N].hostname
    string    Domain name. If it is left blank, the IP address is used.
  items.[N].data.spec.items.[N].ports.[N].paths.[N].path
    string    URL.
  items.[N].data.spec.items.[N].ports.[N].paths.[N].url_match_mode
    string    URL path matching mode. Options: STARTS_WITH, REGEX, and EQUAL_TO.
  items.[N].data.spec.items.[N].ports.[N].elb_id
    string    Selected ELB ID.
  items.[N].data.spec.items.[N].elb_id
    string    Selected ELB ID.
  items.[N].data.spec.items.[N].public_ip
    string    Response body parameter, which indicates the public IP address of the selected ELB.
  items.[N].data.spec.items.[N].private_ip
    string    Response body parameter, which indicates the private IP address of the selected ELB.
  items.[N].data.spec.scale_strategy
    string    AS policy type.
    
    This parameter is returned when type under Configuration is set to scaling.
  items.[N].data.spec.max_replica_count
    integer    Maximum number of instances that can be scaled in an AS policy.
    
    This parameter is returned when type under Configuration is set to scaling.
  items.[N].data.spec.min_replica_count
    integer    Minimum number of instances that can be scaled in an AS policy.
    
    This parameter is returned when type under Configuration is set to scaling.
  items.[N].data.spec.advanced.scaledown_stabilization_seconds
    integer    Cooling time window for scale-in.
  items.[N].data.spec.advanced.scaledown_rate
    integer    Scale-in step.
  items.[N].data.spec.advanced.scaleup_stabilization_seconds
    integer    Cooling time window for scale-out.
  items.[N].data.spec.advanced.scaleup_rate
    integer    Scale-out step.
  items.[N].data.spec.advanced.disable_scaledown
    boolean    Whether to disable automatic scale-in.
  items.[N].data.spec.triggers.[N].type
    string    Metric type.
  items.[N].data.spec.triggers.[N].metadata.type
    string    Data type, which can only be Utilization.
    
    This parameter is mandatory when type under ScaleConfigurationDataTrigger is set to cpu or memory.
  items.[N].data.spec.triggers.[N].metadata.value
    string    Threshold for triggering scaling.
    
    This parameter is mandatory when type under ScaleConfigurationDataTrigger is set to cpu or memory.
  items.[N].data.spec.triggers.[N].metadata.period_type
    string    Validity period.
    
    This parameter is mandatory when type under ScaleConfigurationDataTrigger is set to cron.
  items.[N].data.spec.triggers.[N].metadata.schedulers.[N].cron
    string    Trigger time, which is a cron expression consisting of five fields.
  items.[N].data.spec.triggers.[N].metadata.schedulers.[N].target_replica
    integer    Number of required instances.
  items.[N].data.spec.volumes.[N].volume_id
    string    Cloud storage ID.
  items.[N].data.spec.volumes.[N].resource_name
    string    Cloud storage name.
  items.[N].data.spec.volumes.[N].resource_type
    string    Resource type.
  items.[N].data.spec.volumes.[N].resource_sub_type
    string    Resource sub-type.
  items.[N].data.spec.volumes.[N].umask
    string    Default permission on a directory or file. SFS 3.0 cloud storage does not support this parameter. Default value: 0027.
  items.[N].data.spec.volumes.[N].mount_info.[N].path
    string    Container mount path.
  items.[N].data.spec.volumes.[N].mount_info.[N].sub_path
    string    Subpath.
  items.[N].data.spec.volumes.[N].mount_info.[N].access_mode
    string    Read or write permission.
  items.[N].data.spec.livenessProbe.periodSeconds
    integer    Detection period. Unit: second.
  items.[N].data.spec.livenessProbe.initialDelaySeconds
    integer    Latency. Unit: second.
  items.[N].data.spec.livenessProbe.timeoutSeconds
    integer    Timeout. Unit: second.
  items.[N].data.spec.livenessProbe.successThreshold
    integer    Success threshold.
  items.[N].data.spec.livenessProbe.failureThreshold
    integer    Failure threshold.
  items.[N].data.spec.livenessProbe.httpGet.path
    string    URL.
  items.[N].data.spec.livenessProbe.httpGet.port
    integer    Port.
  items.[N].data.spec.livenessProbe.httpGet.scheme
    string    Protocol.
  items.[N].data.spec.livenessProbe.tcpSocket.port
    integer    Port.
  items.[N].data.spec.livenessProbe.exec.command.[N]
    array<string>    Shell statement.
  items.[N].data.spec.startupProbe.periodSeconds
    integer    Detection period. Unit: second.
  items.[N].data.spec.startupProbe.initialDelaySeconds
    integer    Latency. Unit: second.
  items.[N].data.spec.startupProbe.timeoutSeconds
    integer    Timeout. Unit: second.
  items.[N].data.spec.startupProbe.successThreshold
    integer    Success threshold.
  items.[N].data.spec.startupProbe.failureThreshold
    integer    Failure threshold.
  items.[N].data.spec.startupProbe.httpGet.path
    string    URL.
  items.[N].data.spec.startupProbe.httpGet.port
    integer    Port.
  items.[N].data.spec.startupProbe.httpGet.scheme
    string    Protocol.
  items.[N].data.spec.startupProbe.tcpSocket.port
    integer    Port.
  items.[N].data.spec.startupProbe.exec.command.[N]
    array<string>    Shell statement.
  items.[N].data.spec.readinessProbe.periodSeconds
    integer    Detection period. Unit: second.
  items.[N].data.spec.readinessProbe.initialDelaySeconds
    integer    Latency. Unit: second.
  items.[N].data.spec.readinessProbe.timeoutSeconds
    integer    Timeout. Unit: second.
  items.[N].data.spec.readinessProbe.successThreshold
    integer    Success threshold.
  items.[N].data.spec.readinessProbe.failureThreshold
    integer    Failure threshold.
  items.[N].data.spec.readinessProbe.httpGet.path
    string    URL.
  items.[N].data.spec.readinessProbe.httpGet.port
    integer    Port.
  items.[N].data.spec.readinessProbe.httpGet.scheme
    string    Protocol.
  items.[N].data.spec.readinessProbe.tcpSocket.port
    integer    Port.
  items.[N].data.spec.readinessProbe.exec.command.[N]
    array<string>    Shell statement.
  items.[N].data.spec.postStart.exec.command.[N]
    array<string>    Shell statement.
  items.[N].data.spec.preStop.exec.command.[N]
    array<string>    Shell statement.
  items.[N].data.spec.log_paths.[N]
    array<string>    Custom local disk log path array.
    
    This parameter is returned when type under Configuration is set to log.
  items.[N].data.spec.cloud_storage_log_paths.[N].dir_path
    string    Container mount path.
  items.[N].data.spec.cloud_storage_log_paths.[N].file_name_pattern
    string    Log file name matching mode.
  items.[N].data.spec.instrumentation
    string    Agent injection mode.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.apm_application
    string    APM 2.0 application.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.type
    string    Monitoring system type, including apm2 and opentelemetry.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.app_name
    string    APM 2.0 component.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.instance_name
    string    APM 2.0 instance.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.env_name
    string    APM 2.0 environment.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.image_pull_policy
    string    Agent image update policy, which has been discarded and migrated to the monitoring system.
    
    - Always: automatic upgrade upon restart. The system downloads the image upon each restart.
    - IfNotPresent: manual upgrade. Download an image only when no local image is available.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.version
    string    Enhanced/OpenTelemetry probe version, which has been discarded and migrated to the monitoring system.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.access_key
    string    APM 2.0 access key, which has been discarded and migrated to the monitoring system.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.access_value
    string    APM 2.0 access key value, which has been discarded and migrated to the monitoring system.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.business
    string    APM 2.0 application, which is the same as apm_application and has been discarded.
    
    This parameter is returned when type under Configuration is set to apm2.
  items.[N].data.spec.path
    string    Collection path for custom metric monitoring.
    
    This parameter is returned when type under Configuration is set to customMetric.
  items.[N].data.spec.port
    integer    Collection port for custom metric monitoring.
    
    This parameter is returned when type under Configuration is set to customMetric.
  items.[N].data.spec.metrics.[N]
    array<string>    Metric for custom monitoring.
    
    This parameter is returned when type under Configuration is set to customMetric.
  items.[N].data.metadata.annotations.{*}
    string    Additional parameters.
    
    Assume that you need to use the weighted round robin algorithm for load balancing and disable health check. The configuration is as follows:
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  items.[N].operated_at
    string    Operation time.
  items.[N].operation_id
    string    Operation ID.
  items.[N].type
    string    Component configuration type.
  items.[N].is_activated
    boolean    Whether the configuration has taken effect.
  items.[N].is_using
    boolean    Whether the configuration is in use.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"ComponentConfiguration\",\n  \"items\": [\n    {\n      \"type\": \"env\",\n      \"data\": {\n        \"spec\": {\n          \"envs\": {\n            \"TZ\": \"Asia/Shanghai\"\n          },\n          \"env_references\": [\n            {\n              \"env_name\": \"test\",\n              \"value_from\": {\n              \"name\": \"test\",\n              \"reference_type\": \"dewSecret\"\n              }\n            }\n          ]\n        }\n      },\n      \"operation_id\": \"68e82e30-190d-40b2-9680-98a66ccb2f8f\",\n      \"operated_at\": \"2023-02-16T06:35:46.23126Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"volume\",\n      \"data\": {\n        \"spec\": {\n          \"volumes\": [\n            {\n              \"volume_id\": \"bef119d0-c7d1-4b58-9794-8b74faf80a59\",\n              \"resource_name\": \"test-nacos\",\n              \"resource_type\": \"\",\n              \"resource_sub_type\": \"object_bucket\",\n              \"mount_info\": [\n                {\n                  \"path\": \"/tmp\",\n                  \"access_mode\": \"ReadWriteMany\",\n                  \"create_time\": \"2023-02-16T03:22:59.599Z\"\n                }\n              ]\n            },\n            {\n              \"volume_id\": \"a061934d-52e3-4b36-aea7-6c51879f84c9\",\n              \"resource_name\": \"test\",\n              \"resource_type\": \"\",\n              \"resource_sub_type\": \"parallel_file_system\",\n              \"mount_info\": [\n                {\n                  \"path\": \"/temp\",\n                  \"access_mode\": \"ReadWriteMany\",\n                  \"create_time\": \"2023-02-16T03:25:08.841Z\"\n                }\n              ]\n            }\n          ]\n        }\n      },\n      \"operation_id\": \"68e82e30-190d-40b2-9680-98a66ccb2f8f\",\n      \"operated_at\": \"2023-02-16T06:35:46.23126Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"rds\",\n      \"data\": {\n        \"spec\": {\n          \"rds_id\": \"a5fdee4cf88c4277a68688a014f444bdin01\",\n          \"rds_port\": \"\",\n          \"rds_address\": \"100.xx.xx.xxx\",\n          \"rds_db_name\": \"cae\",\n          \"rds_password\": \"xxx\",\n          \"rds_username\": \"cae\"\n        }\n      },\n      \"operation_id\": \"b4ce410c-3ac3-40ae-9f11-0c8b98c2df19\",\n      \"operated_at\": \"2023-02-16T02:14:03.416282Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"scaling\",\n      \"data\": {\n        \"spec\": {\n          \"scale_strategy\": \"mix\",\n          \"max_replica_count\": 2,\n          \"min_replica_count\": 1,\n          \"advanced\": {\n            \"scaledown_stabilization_seconds\": 300,\n            \"scaledown_rate\": 99,\n            \"scaleup_stabilization_seconds\": 0,\n            \"scaleup_rate\": 4,\n            \"disable_scaledown\": false\n          },\n          \"triggers\": [\n            {\n              \"metadata\": {\n                \"period_type\": \"day\",\n                \"schedulers\": [\n                  {\n                    \"cron\": \"00 01 * * *\",\n                    \"target_replica\": 2\n                  },\n                  {\n                    \"cron\": \"00 02 * * *\",\n                    \"target_replica\": 1\n                  }\n                ]\n              },\n              \"type\": \"cron\"\n            },\n            {\n              \"metadata\": {\n                \"type\": \"Utilization\",\n                \"value\": \"10\"\n              },\n              \"type\": \"cpu\"\n            },\n            {\n              \"metadata\": {\n                \"type\": \"Utilization\",\n                \"value\": \"20\"\n              },\n              \"type\": \"memory\"\n            }\n          ]\n        }\n      },\n      \"operation_id\": \"02c81e5a-251b-4921-878e-a8f78efbadd1\",\n      \"operated_at\": \"2023-02-16T07:03:07.711734Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"access\",\n      \"data\": {\n        \"metadata\": {\n          \"annotations\": {\n            \"deployBackend\": \"k8s\",\n            \"kubernetes.io/elb.health-check-flag\": \"off\",\n            \"kubernetes.io/elb.lb-algorithm\": \"ROUND_ROBIN\"\n          }\n        },\n        \"spec\": {\n          \"ip\": \"100.xx.xx.xxx\",\n          \"items\": [\n            {\n              \"type\": \"ClusterIP\",\n              \"domain_names\": [\n                \"test-test-config\"\n              ],\n              \"ports\": [\n                {\n                  \"ip\": \"\",\n                  \"name\": \"loadBalancer-5x095cix5deo\",\n                  \"target_port\": 80,\n                  \"port\": 8080,\n                  \"protocol\": \"TCP\"\n                }\n              ]\n            },\n            {\n              \"type\": \"LoadBalancer\",\n              \"access_control\": {\n                \"type\": \"white\",\n                \"ip_list\": [\n                  \"1.1.1.1\"\n                ]\n              },\n              \"elb_id\":\"f5de88cc-64be-4f70-ac17-db745eb12345\",\n              \"ports\": [\n                {\n                  \"ip\": \"\",\n                  \"name\": \"loadBalancer-0yzp5ud3w2pa\",\n                  \"target_port\": 80,\n                  \"port\": 8080,\n                  \"protocol\": \"TCP\"\n                }\n              ]\n            }\n          ]\n        },\n        \"ref\": {\n          \"id\": \"f5de88cc-64be-4f70-ac17-db745eb76e67\"\n        }\n      },\n      \"operation_id\": \"68e82e30-190d-40b2-9680-98a66ccb2f8f\",\n      \"operated_at\": \"2023-02-16T06:35:46.23126Z\",\n      \"is_activated\": true,\n      \"is_using\": true\n    },\n    {\n      \"type\": \"lifecycle\",\n      \"data\": {\n        \"api_version\": \"v1\",\n        \"kind\": \"lifecycle\",\n        \"spec\": {\n          \"postStart\": {\n            \"exec\": {\n              \"command\": [\n                \"/bin/sh\",\n                \"-c\",\n                \"echo service start\"\n              ]\n            }\n          },\n          \"preStop\": {\n            \"exec\": {\n              \"command\": [\n                \"/bin/sh\",\n                \"-c\",\n                \"echo service end\"\n              ]\n            }\n          }\n        }\n      },\n      \"operation_id\": \"69bcf986-6f83-4f43-9ca1-595684ba0748\",\n      \"operated_at\": \"2023-02-16T07:05:05.610439Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"cse\",\n      \"data\": {\n        \"spec\": {\n          \"cse_id\": \"25779525-1aac-44be-abda-f9164f1b41b8\",\n          \"config_center_addr\": \"https://192.168.1.xxx:30103,https://192.168.1.xxx:30103\",\n          \"service_center_addr\": \"https://192.168.1.xxx:30100,https://192.168.1.xxx:30100\"\n        }\n      },\n      \"operation_id\": \"945305ee-8be5-4826-9215-45a0b545ed13\",\n      \"operated_at\": \"2023-02-16T07:10:38.937075Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"healthCheck\",\n      \"data\": {\n        \"spec\": {\n          \"livenessProbe\": {\n            \"httpGet\": {\n              \"path\": \"\",\n              \"port\": 80,\n              \"scheme\": \"HTTP\"\n            },\n            \"initialDelaySeconds\": 0,\n            \"timeoutSeconds\": 1,\n            \"periodSeconds\": 10,\n            \"successThreshold\": 1,\n            \"failureThreshold\": 3\n          },\n          \"readinessProbe\": {\n            \"httpGet\": {\n              \"path\": \"\",\n              \"port\": 80,\n              \"scheme\": \"HTTP\"\n            },\n            \"initialDelaySeconds\": 0,\n            \"timeoutSeconds\": 1,\n            \"periodSeconds\": 10,\n            \"successThreshold\": 1,\n            \"failureThreshold\": 3\n          },\n          \"startupProbe\": {\n            \"httpGet\": {\n              \"path\": \"\",\n              \"port\": 80,\n              \"scheme\": \"HTTP\",\n              \"httpHeaders\": [\n                {\n                  \"name\": \"x-auth-token\",\n                  \"value\": \"xxx\"\n                }\n              ]\n            },\n            \"initialDelaySeconds\": 0,\n            \"timeoutSeconds\": 1,\n            \"periodSeconds\": 10,\n            \"successThreshold\": 1,\n            \"failureThreshold\": 3\n          }\n        }\n      },\n      \"operation_id\": \"2361fba9-ee7e-405d-8b05-afc945a43e65\",\n      \"operated_at\": \"2023-02-16T07:07:23.193231Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"customMetric\",\n      \"data\": {\n        \"metadata\": {\n          \"annotations\": {\n            \"deployBackend\": \"k8s\"\n          },\n          \"created_at\": \"0001-01-01T00:00:00Z\",\n          \"updated_at\": \"0001-01-01T00:00:00Z\"\n        },\n        \"spec\": {\n          \"port\": 2112,\n          \"path\": \"/metrics\",\n          \"metrics\": [\n            \"myapp_processed_ops_total\"\n          ]\n        },\n        \"ref\": {\n          \"id\": \"17b7f411-5a34-4319-abfc-34f6cf774a44\"\n        }\n      },\n      \"operation_id\": \"a79a7c8d-6d5e-41ec-892b-973d11f5e835\",\n      \"operated_at\": \"2023-08-30T11:21:22.222476Z\",\n      \"is_activated\": false,\n      \"is_using\": false\n    }\n  ]\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
