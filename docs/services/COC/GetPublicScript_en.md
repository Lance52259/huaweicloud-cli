# GetPublicScript

Displaying public script details.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/job/public-scripts/{{script_uuid}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --script_uuid
    required    string    path    Common script UUID
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC GetPublicScript --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC GetPublicScript --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "script_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC GetPublicScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.script_uuid
    string    Script UUID.
  data.name
    string    Script
  data.description
    string    Description
  data.type
    string    Script Type
    Shell: shell script,
    PYTHON:Python script,
    BAT:Bat script,
  data.content
    string    Script Content
  data.script_params.[N].param_name
    string    The parameter name can contain only letters, digits, and underscores (_).
  data.script_params.[N].param_value
    string    1.The parameter length ranges from 1 to 4096 characters.
    2.The value can contain uppercase letters, lowercase letters, digits, and special characters (_-/.* ?:", =+@#\[{]}).
    3.Continuous '.' is not allowed.
  data.script_params.[N].param_description
    string    Description
  data.script_params.[N].param_order
    integer    This parameter is deprecated and does not take effect.
  data.script_params.[N].sensitive
    boolean    Whether a parameter is sensitive.
  data.gmt_created
    integer    Created
  data.properties.risk_level
    string    Risk Level
    LOW: low risk
    MEDIUM: Medium risk
    HIGH: high risk
  data.properties.version
    string    Script version number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "content": "echo \"${aaa}\"",
    "description": "Test echo.",
    "gmt_created": 1686059454716,
    "name": "testEcho",
    "properties": {
      "risk_level": "LOW",
      "version": "v1.0.0"
    },
    "provider": "HWC.ECS",
    "script_params": [
      {
        "param_description": "Test parameters",
        "param_name": "value",
        "param_order": 1,
        "param_value": "aaa",
        "sensitive": false
      }
    ],
    "script_uuid": "SC2023083111030804153ddb7",
    "type": "SHELL"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
