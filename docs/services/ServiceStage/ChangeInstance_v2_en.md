# ChangeInstance

This API is used to modify an application component instance.

- Service: ServiceStage (ServiceStage)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --application_id
    required    string    path    Application ID.
  --component_id
    required    string    path    Component ID.
  --instance_id
    required    string    path    Component instance ID.
  --version
    required    string    body    Application component version that meets version semantics. Example: 1.0.1.
  --artifacts.{*}.auth
    optional    string    body    Authentication mode. Value: iam or none. Default value: iam.
  --artifacts.{*}.properties.{*}
    optional    string    body    Property information.
  --artifacts.{*}.storage
    optional    string    body    Storage mode. Value: swr or obs.
  --artifacts.{*}.type
    optional    string    body    Type. Value: package (VM-based deployment) or image (container-based deployment).
  --artifacts.{*}.url
    optional    string    body    Software package or image address. For the image which is automatically generated using the component source code or software package, the format is "Component name:v${index}".
  --artifacts.{*}.version
    optional    string    body    Version number.
  --configuration.container_spec.containers.[N].env.[N].name
    optional    string    body    The name of the environment variable.
  --configuration.container_spec.containers.[N].env.[N].value
    optional    string    body    The value of the environment variable.
  --configuration.container_spec.containers.[N].lifecycle.entrypoint.args.[N]
    optional    array<string>    body    -
  --configuration.container_spec.containers.[N].lifecycle.entrypoint.command.[N]
    optional    array<string>    body    -
  --configuration.container_spec.containers.[N].lifecycle.post-start.parameters.command.[N]
    optional    array<string>    body    -
  --configuration.container_spec.containers.[N].lifecycle.post-start.parameters.host
    optional    string    body    -
  --configuration.container_spec.containers.[N].lifecycle.post-start.parameters.path
    optional    string    body    -
  --configuration.container_spec.containers.[N].lifecycle.post-start.parameters.port
    optional    integer    body    -
  --configuration.container_spec.containers.[N].lifecycle.post-start.type
    optional    string    body    -
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.parameters.command.[N]
    optional    array<string>    body    -
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.parameters.host
    optional    string    body    -
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.parameters.path
    optional    string    body    -
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.parameters.port
    optional    integer    body    -
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.type
    optional    string    body    -
  --configuration.container_spec.containers.[N].name
    optional    string    body    Container name.
  --configuration.container_spec.containers.[N].probes.livenessProbe.delay
    optional    integer    body    -
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.command.[N]
    optional    array<string>    body    -
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.host
    optional    string    body    -
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.path
    optional    string    body    -
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.port
    optional    integer    body    -
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.scheme
    optional    string    body    -
  --configuration.container_spec.containers.[N].probes.livenessProbe.timeout
    optional    integer    body    -
  --configuration.container_spec.containers.[N].probes.livenessProbe.type
    optional    string    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.delay
    optional    integer    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.command.[N]
    optional    array<string>    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.host
    optional    string    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.path
    optional    string    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.port
    optional    integer    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.scheme
    optional    string    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.timeout
    optional    integer    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.type
    optional    string    body    -
  --configuration.container_spec.containers.[N].size.id
    optional    string    body    Resource specifications. You can query all supported application resource specifications and obtain the predefined resource specifications.
  --configuration.container_spec.containers.[N].storage.[N].mounts.[N].path
    optional    string    body    Mount Path
  --configuration.container_spec.containers.[N].storage.[N].mounts.[N].readOnly
    optional    boolean    body    -
  --configuration.container_spec.containers.[N].storage.[N].mounts.[N].subPath
    optional    string    body    Subpath of the mount path
  --configuration.container_spec.containers.[N].storage.[N].parameters.defaultMode
    optional    integer    body    Specifies the mounting permission. The value is in decimal notation, for example, 384.
  --configuration.container_spec.containers.[N].storage.[N].parameters.medium
    optional    string    body    Applicable to storage of the EmptyDir type. If the parameter is not transferred, the default disk medium is used. If the parameter is transferred, the memory storage function is enabled.
  --configuration.container_spec.containers.[N].storage.[N].parameters.name
    optional    string    body    Specifies the name of a configuration item, key, or PVC. This parameter is applicable to the ConfigMap, Secret, and PersistentVolumeClaim storage types.
  --configuration.container_spec.containers.[N].storage.[N].parameters.path
    optional    string    body    Host path, which is applicable to the storage type of HostPath.
  --configuration.container_spec.containers.[N].storage.[N].type
    optional    string    body    -
  --configuration.container_spec.type
    optional    string    body    Workload type.
  --configuration.env.[N].name
    optional    string    body    The name of the environment variable.
  --configuration.env.[N].value
    optional    string    body    The value of the environment variable.
  --configuration.lifecycle.entrypoint.args.[N]
    optional    array<string>    body    -
  --configuration.lifecycle.entrypoint.command.[N]
    optional    array<string>    body    -
  --configuration.lifecycle.post-start.parameters.command.[N]
    optional    array<string>    body    -
  --configuration.lifecycle.post-start.parameters.host
    optional    string    body    -
  --configuration.lifecycle.post-start.parameters.path
    optional    string    body    -
  --configuration.lifecycle.post-start.parameters.port
    optional    integer    body    -
  --configuration.lifecycle.post-start.type
    optional    string    body    -
  --configuration.lifecycle.pre-stop.parameters.command.[N]
    optional    array<string>    body    -
  --configuration.lifecycle.pre-stop.parameters.host
    optional    string    body    -
  --configuration.lifecycle.pre-stop.parameters.path
    optional    string    body    -
  --configuration.lifecycle.pre-stop.parameters.port
    optional    integer    body    -
  --configuration.lifecycle.pre-stop.type
    optional    string    body    -
  --configuration.probes.livenessProbe.delay
    optional    integer    body    -
  --configuration.probes.livenessProbe.parameters.command.[N]
    optional    array<string>    body    -
  --configuration.probes.livenessProbe.parameters.host
    optional    string    body    -
  --configuration.probes.livenessProbe.parameters.path
    optional    string    body    -
  --configuration.probes.livenessProbe.parameters.port
    optional    integer    body    -
  --configuration.probes.livenessProbe.parameters.scheme
    optional    string    body    -
  --configuration.probes.livenessProbe.timeout
    optional    integer    body    -
  --configuration.probes.livenessProbe.type
    optional    string    body    -
  --configuration.probes.readinessProbe.delay
    optional    integer    body    -
  --configuration.probes.readinessProbe.parameters.command.[N]
    optional    array<string>    body    -
  --configuration.probes.readinessProbe.parameters.host
    optional    string    body    -
  --configuration.probes.readinessProbe.parameters.path
    optional    string    body    -
  --configuration.probes.readinessProbe.parameters.port
    optional    integer    body    -
  --configuration.probes.readinessProbe.parameters.scheme
    optional    string    body    -
  --configuration.probes.readinessProbe.timeout
    optional    integer    body    -
  --configuration.probes.readinessProbe.type
    optional    string    body    -
  --configuration.scheduler.affinity.application
    optional    string    body    -
  --configuration.scheduler.affinity.az
    optional    string    body    -
  --configuration.scheduler.affinity.node
    optional    string    body    -
  --configuration.scheduler.anti-affinity.application
    optional    string    body    -
  --configuration.scheduler.anti-affinity.az
    optional    string    body    -
  --configuration.scheduler.anti-affinity.node
    optional    string    body    -
  --configuration.storage.[N].mounts.[N].path
    optional    string    body    Mount Path
  --configuration.storage.[N].mounts.[N].readOnly
    optional    boolean    body    -
  --configuration.storage.[N].mounts.[N].subPath
    optional    string    body    Subpath of the mount path
  --configuration.storage.[N].parameters.defaultMode
    optional    integer    body    Specifies the mounting permission. The value is in decimal notation, for example, 384.
  --configuration.storage.[N].parameters.medium
    optional    string    body    Applicable to storage of the EmptyDir type. If the parameter is not transferred, the default disk medium is used. If the parameter is transferred, the memory storage function is enabled.
  --configuration.storage.[N].parameters.name
    optional    string    body    Specifies the name of a configuration item, key, or PVC. This parameter is applicable to the ConfigMap, Secret, and PersistentVolumeClaim storage types.
  --configuration.storage.[N].parameters.path
    optional    string    body    Host path, which is applicable to the storage type of HostPath.
  --configuration.storage.[N].type
    optional    string    body    -
  --configuration.strategy.upgrade
    optional    string    body    Deployment Policy
  --description
    optional    string    body    Description.
  --external_accesses.[N].address
    optional    string    body    Access address.
  --external_accesses.[N].create_time
    optional    integer    body    Creation time.
  --external_accesses.[N].forward_port
    optional    integer    body    Port for listening to an application component process.
  --external_accesses.[N].id
    optional    string    body    ID.
  --external_accesses.[N].protocol
    optional    string    body    Protocol.
  --external_accesses.[N].status
    optional    string    body    Status.
  --external_accesses.[N].type
    optional    string    body    Type.
  --external_accesses.[N].update_time
    optional    integer    body    Update time.
  --flavor_id
    optional    string    body    Resource specifications.
  --refer_resources.[N].id
    optional    string    body    Resource ID.
  --refer_resources.[N].parameters
    optional    object    body    Reference resource parameter.
  --refer_resources.[N].refer_alias
    optional    string    body    Application alias. This parameter is available only when type is set to dcs. Value: "distributed_session", "distributed_cache",or "distributed_session, distributed_cache" (default).
  --refer_resources.[N].type
    optional    string    body    Resource type. Basic resources: cce, ecs, and as. Optional resources: rds, dcs, elb, cse, and other services.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ServiceStage ChangeInstance/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ServiceStage ChangeInstance/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "artifacts": {
      "{*}": {
        "auth": "string",
        "properties": {
          "{*}": "value"
        },
        "storage": "swr",
        "type": "image",
        "url": "string",
        "version": "string"
      }
    },
    "configuration": {
      "container_spec": {
        "containers": [
          {
            "env": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "lifecycle": {
              "entrypoint": {
                "args": [
                  {}
                ],
                "command": [
                  {}
                ]
              },
              "post-start": {
                "parameters": {
                  "command": [
                    {}
                  ],
                  "host": "string",
                  "path": "string",
                  "port": 0
                },
                "type": "string"
              },
              "pre-stop": {
                "parameters": {
                  "command": [
                    {}
                  ],
                  "host": "string",
                  "path": "string",
                  "port": 0
                },
                "type": "string"
              }
            },
            "name": "string",
            "probes": {
              "livenessProbe": {
                "delay": 0,
                "parameters": {
                  "command": [
                    {}
                  ],
                  "host": "string",
                  "path": "string",
                  "port": 0,
                  "scheme": "HTTP"
                },
                "timeout": 0,
                "type": "http"
              },
              "readinessProbe": {
                "delay": 0,
                "parameters": {
                  "command": [
                    {}
                  ],
                  "host": "string",
                  "path": "string",
                  "port": 0,
                  "scheme": "HTTP"
                },
                "timeout": 0,
                "type": "http"
              }
            },
            "size": {
              "id": "string"
            },
            "storage": [
              {
                "mounts": [
                  {
                    "path": "string",
                    "readOnly": true,
                    "subPath": "string"
                  }
                ],
                "parameters": {
                  "defaultMode": 0,
                  "medium": "string",
                  "name": "string",
                  "path": "string"
                },
                "type": "HostPath"
              }
            ]
          }
        ],
        "type": "string"
      },
      "env": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "lifecycle": {
        "entrypoint": {
          "args": [
            {}
          ],
          "command": [
            {}
          ]
        },
        "post-start": {
          "parameters": {
            "command": [
              {}
            ],
            "host": "string",
            "path": "string",
            "port": 0
          },
          "type": "string"
        },
        "pre-stop": {
          "parameters": {
            "command": [
              {}
            ],
            "host": "string",
            "path": "string",
            "port": 0
          },
          "type": "string"
        }
      },
      "probes": {
        "livenessProbe": {
          "delay": 0,
          "parameters": {
            "command": [
              {}
            ],
            "host": "string",
            "path": "string",
            "port": 0,
            "scheme": "HTTP"
          },
          "timeout": 0,
          "type": "http"
        },
        "readinessProbe": {
          "delay": 0,
          "parameters": {
            "command": [
              {}
            ],
            "host": "string",
            "path": "string",
            "port": 0,
            "scheme": "HTTP"
          },
          "timeout": 0,
          "type": "http"
        }
      },
      "scheduler": {
        "affinity": {
          "application": "string",
          "az": "string",
          "node": "string"
        },
        "anti-affinity": {
          "application": "string",
          "az": "string",
          "node": "string"
        }
      },
      "storage": [
        {
          "mounts": [
            {
              "path": "string",
              "readOnly": true,
              "subPath": "string"
            }
          ],
          "parameters": {
            "defaultMode": 0,
            "medium": "string",
            "name": "string",
            "path": "string"
          },
          "type": "HostPath"
        }
      ],
      "strategy": {
        "upgrade": "string"
      }
    },
    "description": "string",
    "external_accesses": [
      {
        "address": "string",
        "create_time": 0,
        "forward_port": 0,
        "id": "string",
        "protocol": "HTTP",
        "status": "NORMAL",
        "type": "AUTO_GENERATED",
        "update_time": 0
      }
    ],
    "flavor_id": "MICRO-5G:0.5C:1G",
    "refer_resources": [
      {
        "id": "string",
        "parameters": {},
        "refer_alias": "string",
        "type": "security_group"
      }
    ],
    "version": "string"
  },
  "path": {
    "application_id": "value",
    "component_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ServiceStage ChangeInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
