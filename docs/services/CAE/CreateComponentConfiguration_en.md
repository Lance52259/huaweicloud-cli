# CreateComponentConfiguration

This API is used to add a component configuration.

- Service: CAE (CAE)
- API Version: v1
- Request: `POST /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/configurations`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
  --api_version
    required    string    body    API version. Fixed value: v1.
  --items.[N].type
    required    string    body    Component configuration type.
  --kind
    required    string    body    API type. Fixed value: ComponentConfiguration.
  --items.[N].data.metadata.annotations.{*}
    optional    string    body    Additional parameters.
    
    Assume that you need to use the weighted round robin algorithm for load balancing and disable health check. The configuration is as follows:
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  --items.[N].data.spec.advanced.disable_scaledown
    optional    boolean    body    Whether to disable automatic scale-in.
  --items.[N].data.spec.advanced.scaledown_rate
    optional    integer    body    Scale-in step.
  --items.[N].data.spec.advanced.scaledown_stabilization_seconds
    optional    integer    body    Cooling time window for scale-in.
  --items.[N].data.spec.advanced.scaleup_rate
    optional    integer    body    Scale-out step.
  --items.[N].data.spec.advanced.scaleup_stabilization_seconds
    optional    integer    body    Cooling time window for scale-out.
  --items.[N].data.spec.cloud_storage_log_paths.[N].dir_path
    optional    string    body    Container mount path.
  --items.[N].data.spec.cloud_storage_log_paths.[N].file_name_pattern
    optional    string    body    Log file name matching mode.
  --items.[N].data.spec.config_center_addr
    optional    string    body    Address of the CSE configuration center.
    
    This parameter is mandatory when type under ConfigurationItem is set to cse.
  --items.[N].data.spec.cse_id
    optional    string    body    CSE engine ID.
    
    This parameter is mandatory when type under ConfigurationItem is set to cse.
  --items.[N].data.spec.envs.{*}
    optional    string    body    Environment variable.
    Common environment variables:
    - TZ: time zone. For example, set Asia/Shanghai for GMT+08:00.
    - LANG: language.
  --items.[N].data.spec.instrumentation
    optional    string    body    Agent injection mode.
    
    This parameter is mandatory when type under ConfigurationItem is set to apm2.
  --items.[N].data.spec.ip
    optional    string    body    EIP, which is returned when no domain name is configured.
  --items.[N].data.spec.items.[N].access_control.black.[N]
    optional    array<string>    body    Blacklist array.
    - Each line must contain an IP address or a CIDR block and end with a line break.
    - You can add a maximum of 300 IP addresses or CIDR blocks to each IP address group.
  --items.[N].data.spec.items.[N].access_control.white.[N]
    optional    array<string>    body    Whitelist array.
    - Each line must contain an IP address or a CIDR block and end with a line break.
    - You can add a maximum of 300 IP addresses or CIDR blocks to each IP address group.
  --items.[N].data.spec.items.[N].domain_names.[N]
    optional    array<string>    body    Domain name for private network access.
  --items.[N].data.spec.items.[N].elb_id
    optional    string    body    Selected ELB ID.
  --items.[N].data.spec.items.[N].metadata.annotations.{*}
    optional    string    body    Additional parameters.
    
    Assume that you need to use the weighted round robin algorithm for load balancing and disable health check. The configuration is as follows:
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  --items.[N].data.spec.items.[N].operator
    optional    string    body    Configuration mode.
    - If the value of operator is empty, the full overwrite mode is used. Otherwise, the addition, deletion, and modification mode is used.
    - When the addition, deletion, and modification mode is used, the value of operator can be add, copy, modify, or delete, indicating to add, copy an element with a specified UID and add, modify, or delete an element, respectively.
    - When operator is set to copy, modify, or delete, the uid must not be empty and must exist in the configuration that takes effect last time.
    - When operator is set to copy or modify, if all fields except uid in the fields of the same level as operator are not set or left empty, or the list is empty, the value of the same field of the element specified by uid in the last effective configuration is retained. In addition, the operator values of all elements in the list, parent list, and child list must be empty or not empty.
  --items.[N].data.spec.items.[N].ports.[N].certificate
    optional    string    body    Certificate.
  --items.[N].data.spec.items.[N].ports.[N].default_certificate
    optional    string    body    Default certificate, which is configured when the access mode is set to Ingress and protocol is set to HTTPS. It will be used if SNI is not configured.
  --items.[N].data.spec.items.[N].ports.[N].elb_id
    optional    string    body    Selected ELB ID.
  --items.[N].data.spec.items.[N].ports.[N].operator
    optional    string    body    Configuration mode.
    - If the value of operator is empty, the full overwrite mode is used. Otherwise, the addition, deletion, and modification mode is used.
    - When the addition, deletion, and modification mode is used, the value of operator can be add, copy, modify, or delete, indicating to add, copy an element with a specified UID and add, modify, or delete an element, respectively.
    - When operator is set to copy, modify, or delete, the uid must not be empty and must exist in the configuration that takes effect last time.
    - When operator is set to copy or modify, if all fields except uid in the fields of the same level as operator are not set or left empty, or the list is empty, the value of the same field of the element specified by uid in the last effective configuration is retained. In addition, the operator values of all elements in the list, parent list, and child list must be empty or not empty.
  --items.[N].data.spec.items.[N].ports.[N].paths.[N].hostname
    optional    string    body    Domain name. If it is left blank, the IP address is used.
  --items.[N].data.spec.items.[N].ports.[N].paths.[N].path
    optional    string    body    URL.
  --items.[N].data.spec.items.[N].ports.[N].paths.[N].url_match_mode
    optional    string    body    URL path matching mode. Options: STARTS_WITH, REGEX, and EQUAL_TO.
  --items.[N].data.spec.items.[N].ports.[N].policy
    optional    string    body    Security policy.
  --items.[N].data.spec.items.[N].ports.[N].port
    optional    integer    body    Access port.
  --items.[N].data.spec.items.[N].ports.[N].protocol
    optional    string    body    Protocol. Load balancing supports TCP, HTTP, and HTTPS while route configuration supports HTTP and HTTPS.
  --items.[N].data.spec.items.[N].ports.[N].target_port
    optional    integer    body    Listening port.
  --items.[N].data.spec.items.[N].ports.[N].uid
    optional    string    body    UID of the port.
  --items.[N].data.spec.items.[N].private_ip
    optional    string    body    Response body parameter, which indicates the private IP address of the selected ELB.
  --items.[N].data.spec.items.[N].public_ip
    optional    string    body    Response body parameter, which indicates the public IP address of the selected ELB.
  --items.[N].data.spec.items.[N].type
    optional    string    body    Access mode type.
  --items.[N].data.spec.items.[N].uid
    optional    string    body    UID of the access mode.
  --items.[N].data.spec.livenessProbe.exec.command.[N]
    optional    array<string>    body    Shell statement.
  --items.[N].data.spec.livenessProbe.failureThreshold
    optional    integer    body    Failure threshold.
  --items.[N].data.spec.livenessProbe.httpGet.path
    optional    string    body    URL.
  --items.[N].data.spec.livenessProbe.httpGet.port
    optional    integer    body    Port.
  --items.[N].data.spec.livenessProbe.httpGet.scheme
    optional    string    body    Protocol.
  --items.[N].data.spec.livenessProbe.initialDelaySeconds
    optional    integer    body    Latency. Unit: second.
  --items.[N].data.spec.livenessProbe.periodSeconds
    optional    integer    body    Detection period. Unit: second.
  --items.[N].data.spec.livenessProbe.successThreshold
    optional    integer    body    Success threshold.
  --items.[N].data.spec.livenessProbe.tcpSocket.port
    optional    integer    body    Port.
  --items.[N].data.spec.livenessProbe.timeoutSeconds
    optional    integer    body    Timeout. Unit: second.
  --items.[N].data.spec.log_paths.[N]
    optional    array<string>    body    Custom local disk log path array.
    
    This parameter is mandatory when type under ConfigurationItem is set to log.
  --items.[N].data.spec.max_replica_count
    optional    integer    body    Maximum number of instances that can be scaled in an AS policy.
    
    This parameter is mandatory when type under ConfigurationItem is set to scaling.
  --items.[N].data.spec.metrics.[N]
    optional    array<string>    body    Metric for custom monitoring.
    
    This parameter is mandatory when type under ConfigurationItem is set to customMetric.
  --items.[N].data.spec.min_replica_count
    optional    integer    body    Minimum number of instances that can be scaled in an AS policy.
    
    This parameter is mandatory when type under ConfigurationItem is set to scaling.
  --items.[N].data.spec.path
    optional    string    body    Collection path for custom metric monitoring.
    
    This parameter is mandatory when type under ConfigurationItem is set to customMetric.
  --items.[N].data.spec.port
    optional    integer    body    Collection port for custom metric monitoring.
    
    This parameter is mandatory when type under ConfigurationItem is set to customMetric.
  --items.[N].data.spec.postStart.exec.command.[N]
    optional    array<string>    body    Shell statement.
  --items.[N].data.spec.preStop.exec.command.[N]
    optional    array<string>    body    Shell statement.
  --items.[N].data.spec.rds_address
    optional    string    body    RDS database address.
    
    This parameter is mandatory when type under ConfigurationItem is set to rds.
  --items.[N].data.spec.rds_db_name
    optional    string    body    RDS database name.
    
    This parameter is mandatory when type under ConfigurationItem is set to rds.
  --items.[N].data.spec.rds_id
    optional    string    body    RDS instance ID.
    
    This parameter is mandatory when type under ConfigurationItem is set to rds.
  --items.[N].data.spec.rds_password
    optional    string    body    RDS database password.
    
    This parameter is mandatory when type under ConfigurationItem is set to rds.
  --items.[N].data.spec.rds_port
    optional    string    body    RDS database port.
    
    This parameter is mandatory when type under ConfigurationItem is set to rds.
  --items.[N].data.spec.rds_username
    optional    string    body    RDS database username.
    
    This parameter is mandatory when type under ConfigurationItem is set to rds.
  --items.[N].data.spec.readinessProbe.exec.command.[N]
    optional    array<string>    body    Shell statement.
  --items.[N].data.spec.readinessProbe.failureThreshold
    optional    integer    body    Failure threshold.
  --items.[N].data.spec.readinessProbe.httpGet.path
    optional    string    body    URL.
  --items.[N].data.spec.readinessProbe.httpGet.port
    optional    integer    body    Port.
  --items.[N].data.spec.readinessProbe.httpGet.scheme
    optional    string    body    Protocol.
  --items.[N].data.spec.readinessProbe.initialDelaySeconds
    optional    integer    body    Latency. Unit: second.
  --items.[N].data.spec.readinessProbe.periodSeconds
    optional    integer    body    Detection period. Unit: second.
  --items.[N].data.spec.readinessProbe.successThreshold
    optional    integer    body    Success threshold.
  --items.[N].data.spec.readinessProbe.tcpSocket.port
    optional    integer    body    Port.
  --items.[N].data.spec.readinessProbe.timeoutSeconds
    optional    integer    body    Timeout. Unit: second.
  --items.[N].data.spec.scale_strategy
    optional    string    body    AS policy type.
    
    This parameter is mandatory when type under ConfigurationItem is set to scaling.
  --items.[N].data.spec.service_center_addr
    optional    string    body    Address for service registry and discovery.
    
    This parameter is mandatory when type under ConfigurationItem is set to cse.
  --items.[N].data.spec.startupProbe.exec.command.[N]
    optional    array<string>    body    Shell statement.
  --items.[N].data.spec.startupProbe.failureThreshold
    optional    integer    body    Failure threshold.
  --items.[N].data.spec.startupProbe.httpGet.path
    optional    string    body    URL.
  --items.[N].data.spec.startupProbe.httpGet.port
    optional    integer    body    Port.
  --items.[N].data.spec.startupProbe.httpGet.scheme
    optional    string    body    Protocol.
  --items.[N].data.spec.startupProbe.initialDelaySeconds
    optional    integer    body    Latency. Unit: second.
  --items.[N].data.spec.startupProbe.periodSeconds
    optional    integer    body    Detection period. Unit: second.
  --items.[N].data.spec.startupProbe.successThreshold
    optional    integer    body    Success threshold.
  --items.[N].data.spec.startupProbe.tcpSocket.port
    optional    integer    body    Port.
  --items.[N].data.spec.startupProbe.timeoutSeconds
    optional    integer    body    Timeout. Unit: second.
  --items.[N].data.spec.triggers.[N].metadata.period_type
    optional    string    body    Validity period.
    
    This parameter is mandatory when type under ScaleConfigurationDataTrigger is set to cron.
  --items.[N].data.spec.triggers.[N].metadata.schedulers.[N].cron
    optional    string    body    Trigger time, which is a cron expression consisting of five fields.
  --items.[N].data.spec.triggers.[N].metadata.schedulers.[N].target_replica
    optional    integer    body    Number of required instances.
  --items.[N].data.spec.triggers.[N].metadata.type
    optional    string    body    Data type, which can only be Utilization.
    
    This parameter is mandatory when type under ScaleConfigurationDataTrigger is set to cpu or memory.
  --items.[N].data.spec.triggers.[N].metadata.value
    optional    string    body    Threshold for triggering scaling.
    
    This parameter is mandatory when type under ScaleConfigurationDataTrigger is set to cpu or memory.
  --items.[N].data.spec.triggers.[N].type
    optional    string    body    Metric type.
  --items.[N].data.spec.volumes.[N].mount_info.[N].access_mode
    optional    string    body    Read or write permission.
  --items.[N].data.spec.volumes.[N].mount_info.[N].path
    optional    string    body    Container mount path.
  --items.[N].data.spec.volumes.[N].mount_info.[N].sub_path
    optional    string    body    Subpath.
  --items.[N].data.spec.volumes.[N].resource_name
    optional    string    body    Cloud storage name.
  --items.[N].data.spec.volumes.[N].resource_sub_type
    optional    string    body    Resource sub-type.
  --items.[N].data.spec.volumes.[N].resource_type
    optional    string    body    Resource type.
  --items.[N].data.spec.volumes.[N].umask
    optional    string    body    Default permission on a directory or file. SFS 3.0 cloud storage does not support this parameter. Default value: 0027.
  --items.[N].data.spec.volumes.[N].volume_id
    optional    string    body    Cloud storage ID.
```

## Examples

1. Run `hcloud CAE CreateComponentConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CAE CreateComponentConfiguration --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "api_version": "value",
    "items": [
      {
        "data": {
          "metadata": {
            "annotations": {
              "{*}": "value"
            }
          },
          "spec": {
            "advanced": {
              "disable_scaledown": true,
              "scaledown_rate": 1,
              "scaledown_stabilization_seconds": 1,
              "scaleup_rate": 1,
              "scaleup_stabilization_seconds": 1
            },
            "cloud_storage_log_paths": [
              {
                "dir_path": "value",
                "file_name_pattern": "value"
              }
            ],
            "config_center_addr": "value",
            "cse_id": "value",
            "envs": {
              "{*}": "value"
            },
            "instrumentation": "value",
            "ip": "value",
            "items": [
              {
                "access_control": {
                  "black": [
                    {}
                  ],
                  "white": [
                    {}
                  ]
                },
                "domain_names": [
                  {}
                ],
                "elb_id": "value",
                "metadata": {
                  "annotations": {
                    "{*}": "value"
                  }
                },
                "operator": "value",
                "ports": [
                  {
                    "certificate": "value",
                    "default_certificate": "value",
                    "elb_id": "value",
                    "operator": "value",
                    "paths": [
                      {
                        "hostname": "value",
                        "path": "value",
                        "url_match_mode": "value"
                      }
                    ],
                    "policy": "value",
                    "port": 1,
                    "protocol": "value",
                    "target_port": 1,
                    "uid": "value"
                  }
                ],
                "private_ip": "value",
                "public_ip": "value",
                "type": "value",
                "uid": "value"
              }
            ],
            "livenessProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 1,
              "httpGet": {
                "path": "value",
                "port": 1,
                "scheme": "value"
              },
              "initialDelaySeconds": 1,
              "periodSeconds": 1,
              "successThreshold": 1,
              "tcpSocket": {
                "port": 1
              },
              "timeoutSeconds": 1
            },
            "log_paths": [
              {}
            ],
            "max_replica_count": 1,
            "metrics": [
              {}
            ],
            "min_replica_count": 1,
            "path": "value",
            "port": 1,
            "postStart": {
              "exec": {
                "command": [
                  {}
                ]
              }
            },
            "preStop": {
              "exec": {
                "command": [
                  {}
                ]
              }
            },
            "rds_address": "value",
            "rds_db_name": "value",
            "rds_id": "value",
            "rds_password": "value",
            "rds_port": "value",
            "rds_username": "value",
            "readinessProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 1,
              "httpGet": {
                "path": "value",
                "port": 1,
                "scheme": "value"
              },
              "initialDelaySeconds": 1,
              "periodSeconds": 1,
              "successThreshold": 1,
              "tcpSocket": {
                "port": 1
              },
              "timeoutSeconds": 1
            },
            "scale_strategy": "value",
            "service_center_addr": "value",
            "startupProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 1,
              "httpGet": {
                "path": "value",
                "port": 1,
                "scheme": "value"
              },
              "initialDelaySeconds": 1,
              "periodSeconds": 1,
              "successThreshold": 1,
              "tcpSocket": {
                "port": 1
              },
              "timeoutSeconds": 1
            },
            "triggers": [
              {
                "metadata": {
                  "period_type": "value",
                  "schedulers": [
                    {
                      "cron": "value",
                      "target_replica": 1
                    }
                  ],
                  "type": "value",
                  "value": "value"
                },
                "type": "value"
              }
            ],
            "volumes": [
              {
                "mount_info": [
                  {
                    "access_mode": "value",
                    "path": "value",
                    "sub_path": "value"
                  }
                ],
                "resource_name": "value",
                "resource_sub_type": "value",
                "resource_type": "value",
                "umask": "value",
                "volume_id": "value"
              }
            ]
          }
        },
        "type": "value"
      }
    ],
    "kind": "value"
  },
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CAE CreateComponentConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
