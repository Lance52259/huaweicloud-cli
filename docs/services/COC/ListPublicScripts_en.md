# ListPublicScripts

Obtain the public script list and pagination logic: The limit+marker mode is used to improve the pagination efficiency. Use the auto-increment ID as the marker parameter.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/job/public-scripts`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --X-Language
    optional    string    header    Internationalization flag. zh-cn indicates Chinese, and en-us indicates English.
  --x-project-id
    optional    string    header    Project ID. One project corresponds to one region.
  --x-user-profile
    optional    string    header    IAM5.0 user information
  --limit
    required    integer    query    Pagination parameter: maximum number of records returned on each page.
  --marker
    optional    integer    query    Pagination parameter: ID of the last record on the previous page.
  --name
    optional    string    query    Script name (exact search)
  --name_like
    optional    string    query    Script name (only fuzzy search on the right is supported)
  --risk_level
    optional    string    query    Risk Level
    LOW: low risk
    MEDIUM: Medium risk
    HIGH: high risk
  --type
    optional    string    query    Script Type
    SHIELD: shell script
    PYTHON: Python script
    BAT: bat script
```

## Examples

1. Run `hcloud COC ListPublicScripts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListPublicScripts --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "limit": 1,
    "marker": 1,
    "name": "value",
    "name_like": "value",
    "risk_level": "value",
    "type": "value"
  }
}
```

```bash
hcloud COC ListPublicScripts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.total
    integer    Total number of rules
  data.data.[N].id
    integer    Script auto-increment ID.
  data.data.[N].script_uuid
    string    Script UUID.
  data.data.[N].name
    string    Script
  data.data.[N].type
    string    Script Type
    Shell:shell script
    PYTHON: python script
    BAT:bat script
  data.data.[N].status
    string    Script Status
  data.data.[N].gmt_created
    integer    Created
  data.data.[N].description
    string    Script description:
    Internationalization based on X-Language(X-Language)
  data.data.[N].properties.risk_level
    string    Risk Level
    LOW: low risk
    MEDIUM: Medium risk
    HIGH: high risk
  data.data.[N].properties.version
    string    Script version number
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "data": [
      {
        "description": "Public scripts: Script for changing the password of the ECS administrator account. (Linux shell version)",
        "gmt_created": 1691750512367,
        "id": 12,
        "name": "echotest",
        "properties": {
          "risk_level": "LOW",
          "version": "v1.0.0"
        },
        "script_uuid": "SC2023082920065102fc49ec0",
        "status": "APPROVED",
        "type": "SHELL"
      }
    ],
    "total": 37
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
