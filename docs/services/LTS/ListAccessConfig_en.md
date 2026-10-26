# ListAccessConfig

Querying the Log Access List

- Service: LTS (LTS)
- API Version: v2
- Request: `POST /v3/{{project_id}}/lts/access-config-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --access_config_name_list.[N]
    optional    array<string>    body    Access Configuration Name List
  --access_config_tag_list.[N].key
    optional    string    body    -
  --access_config_tag_list.[N].value
    optional    string    body    -
  --host_group_name_list.[N]
    optional    array<string>    body    Host group name list
  --log_group_name_list.[N]
    optional    array<string>    body    List of log group names
  --log_stream_name_list.[N]
    optional    array<string>    body    List of log stream names
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS ListAccessConfig --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS ListAccessConfig --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "access_config_name_list": [
      {}
    ],
    "access_config_tag_list": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "host_group_name_list": [
      {}
    ],
    "log_group_name_list": [
      {}
    ],
    "log_stream_name_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS ListAccessConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": [
    {
      "access_config_detail": {
        "containerNameRegex": "my",
        "excludeEnvs": {
          "h": "8"
        },
        "excludeK8sLabels": {
          "e": "5"
        },
        "excludeLabels": {
          "b": "2"
        },
        "format": {
          "single": {
            "mode": "system",
            "value": "1678969382000"
          }
        },
        "includeEnvs": {
          "g": "7"
        },
        "includeK8sLabels": {
          "d30": "4"
        },
        "includeLabels": {
          "a": "1"
        },
        "logEnvs": {
          "i": "9"
        },
        "logK8s": {
          "f": "6"
        },
        "logLabels": {
          "c": "3"
        },
        "namespaceRegex": "default",
        "pathType": "container_stdout",
        "paths": [],
        "podNameRegex": "abc",
        "stderr": false,
        "stdout": true
      },
      "access_config_id": "c3152f88-8b06-4f7f-bbbe-129512f49f87",
      "access_config_name": "myapinew322",
      "access_config_tag": [
        {
          "key": "my01",
          "value": "001"
        },
        {
          "key": "my02",
          "value": "002"
        }
      ],
      "access_config_type": "K8S_CCE",
      "binary_collect": false,
      "create_time": 1684467787996,
      "host_group_info": {
        "host_group_id_list": [
          "12b0bbd1-4eda-456b-a641-647aa66bdeab"
        ]
      },
      "log_info": {
        "log_group_id": "9575cb24-290c-478e-a5db-88d6d1dc513b",
        "log_group_name": "my-group",
        "log_stream_id": "3581bee9-8698-476e-a0ba-b0f310ed99cf",
        "log_stream_name": "lts-topic-api"
      },
      "log_split": false
    },
    {
      "access_config_detail": {
        "containerNameRegex": "my",
        "excludeEnvs": {
          "h": "8"
        },
        "excludeK8sLabels": {
          "e": "5"
        },
        "excludeLabels": {
          "b": "2"
        },
        "format": {
          "single": {
            "mode": "system",
            "value": "1678969382000"
          }
        },
        "includeEnvs": {
          "g": "7"
        },
        "includeK8sLabels": {
          "d": "4",
          "d1": "4",
          "d10": "4",
          "d11": "4",
          "d12": "4",
          "d13": "4",
          "d14": "4",
          "d15": "4",
          "d16": "4",
          "d17": "4",
          "d18": "4",
          "d2": "4",
          "d3": "4",
          "d4": "4",
          "d5": "4",
          "d6": "4",
          "d7": "4",
          "d8": "4",
          "d9": "4"
        },
        "includeLabels": {
          "a": "1"
        },
        "logEnvs": {
          "i": "9"
        },
        "logK8s": {
          "f": "6"
        },
        "logLabels": {
          "c": "3"
        },
        "namespaceRegex": "default",
        "pathType": "container_stdout",
        "paths": [],
        "podNameRegex": "abc",
        "stderr": false,
        "stdout": true
      },
      "access_config_id": "550cd738-7b16-4724-9c59-aba61bf16528",
      "access_config_name": "myapinew32",
      "access_config_tag": [
        {
          "key": "my01",
          "value": "001"
        },
        {
          "key": "my02",
          "value": "002"
        }
      ],
      "access_config_type": "K8S_CCE",
      "binary_collect": false,
      "create_time": 1684463134956,
      "host_group_info": {
        "host_group_id_list": [
          "12b0bbd1-4eda-456b-a641-647aa66bdeab"
        ]
      },
      "log_info": {
        "log_group_id": "9575cb24-290c-478e-a5db-88d6d1dc513b",
        "log_group_name": "my-group",
        "log_stream_id": "3581bee9-8698-476e-a0ba-b0f310ed99cf",
        "log_stream_name": "lts-topic-api"
      },
      "log_split": false
    }
  ],
  "total": 2
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.0010",
  "error_msg": "The system encountered an internal error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
