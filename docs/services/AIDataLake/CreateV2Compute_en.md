# CreateV2Compute

Create Compute, supporting name, description, capacity, attributes and tags, returning compute resource details. This API is asynchronous. Can be obtained through List Compute Versions API to get operation results, see List Compute Versions。

- Service: AIDataLake (AIDataLake)
- API Version: v2
- Request: `POST /v2/workspaces/{{workspace_id}}/computes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --workspace_id
    required    string    path    **Parameter Description**: Workspace ID. 
    **Constraints**: N/A. 
    **Value Range**: Length is 32-36 characters, supports uppercase and lowercase English letters, numbers, and hyphens.
    **Default Value**: N/A.
  --capacity.[N].capacity
    required    integer    body    **Parameter Description**: Resource count.
    **Constraints**: N/A.
    **Value Range**: 0~48000。
    **Default Value**: N/A.
  --capacity.[N].spec_code
    required    string    body    **Parameter Description**: Resource specification.
    **Constraints**: N/A.
    **Value Range**: Length is 1-64 characters, obtained from the specification list query.
    **Default Value**: N/A.
  --capacity.[N].type
    required    string    body    **Parameter Description**: Resource type.
    **Constraints**: N/A.
    **Value Range**: 
      - CPU: CPU resource.
      - GPU: GPU resource.
      - NPU: NPU resource.
    **Default Value**: N/A.
  --name
    required    string    body    **Parameter Description**: Compute resource name.
    **Constraints**: Required.
    **Value Range**: Length is 1-63 characters, following RFC 1035 specification, supports lowercase letters, numbers, hyphens, must start with a letter and end with a letter or number.
    **Default Value**: N/A.
  --charge_mode
    optional    string    body    **Parameter Description**: Billing mode.
    **Constraints**: N/A.
    **Value Range**: 
      - postPaid: Pay-per-use billing.
      - prePaid: Subscription billing.
    **Default Value**: postPaid。
  --description
    optional    string    body    **Parameter Description**: Resource description information.
    **Constraints**: N/A.
    **Value Range**: Does not allow exclamation marks, less-than signs, greater-than signs, equals signs, ampersand signs, double quotes, or single quote characters. Length is 0-512 characters.
    **Default Value**: N/A.
  --prometheus_config.aom_prometheus_id
    optional    string    body    **Parameter Description**: AOM Prometheus instance ID.
    **Constraints**: N/A.
    **Value Range**: Length is 0-256 characters, supports English letters, numbers, hyphens and underscores.
    **Default Value**: N/A.
  --prometheus_config.enable
    optional    boolean    body    **Parameter Description**: Whether to connect to AOM.
    **Constraints**: N/A.
    **Value Range**: 
      - true: Connect to AOM.
      - false: Do not connect to AOM.
    **Default Value**: false。
  --properties.{*}
    optional    string    body    **Parameter Description**: Compute resource extra attribute key-value pair mapping.
    **Constraints**: N/A.
    **Value Range**: N/A.
    **Default Value**: N/A.
  --tags.[N].key
    optional    string    body    **Parameter Description**: Resource tag key.
    **Constraints**: N/A.
    **Value Range**: Length 1-128 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
  --tags.[N].value
    optional    string    body    **Parameter Description**: Resource tag value.
    **Constraints**: N/A.
    **Value Range**: Length 0-255 characters, multilingual letters, spaces, numbers, underscores, dots, colons, slashes, equals signs, plus signs, minus signs, @Symbol combination.
    **Default Value**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AIDataLake CreateV2Compute --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AIDataLake CreateV2Compute --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "capacity": [
      {
        "capacity": 1,
        "spec_code": "value",
        "type": "value"
      }
    ],
    "charge_mode": "value",
    "description": "value",
    "name": "value",
    "prometheus_config": {
      "aom_prometheus_id": "value",
      "enable": true
    },
    "properties": {
      "{*}": "value"
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AIDataLake CreateV2Compute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "capacity": [
    {
      "capacity": 8,
      "resource_id": "03141229-84cd-4b1b-9733-dd124320c125",
      "spec_code": "aidatalake.cpu.x86.general.1c4g",
      "type": "CPU"
    }
  ],
  "charge_mode": "postPaid",
  "create_time": "2026-05-14T04:22:18.000+00:00",
  "creator": {
    "domain_id": "domain_id",
    "domain_name": "domain_name",
    "user_id": "user_id",
    "user_name": "user_name"
  },
  "description": "Test compute resource",
  "id": "03141229-84cd-4b1b-9733-dd124320c125",
  "name": "compute-01",
  "status": "PREPARING",
  "tags": [
    {
      "key": "test",
      "value": "ai"
    }
  ],
  "update_time": "2026-05-14T04:22:18.000+00:00"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
