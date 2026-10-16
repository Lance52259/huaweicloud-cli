# ChangeSubjects

Modify or delete a topic level.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `PUT /v2/{{project_id}}/design/subject-levels`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --levels.[N].id
    optional    string    body    ID, which is a string
  --levels.[N].level
    optional    integer    body    Indicates the level. The value ranges from 1 to 7.
  --levels.[N].name_ch
    optional    string    body    Chinese name
  --levels.[N].name_en
    optional    string    body    English name.
```

## Examples

1. Run `hcloud DataArtsStudio ChangeSubjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ChangeSubjects --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "levels": [
      {
        "id": "value",
        "level": 1,
        "name_ch": "value",
        "name_en": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio ChangeSubjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.value.levels.[N].id
    string    ID, which is a string
  data.value.levels.[N].level
    integer    Indicates the level. The value ranges from 1 to 7.
  data.value.levels.[N].name_ch
    string    Chinese name
  data.value.levels.[N].name_en
    string    English name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": {
      "levels": [
        {
          "id": "873154228410097664",
          "level": 1,
          "name_ch": "Subject Area Group",
          "name_en": "Business Domain Group"
        },
        {
          "id": "873154228414291968",
          "level": 2,
          "name_ch": "Subject Area",
          "name_en": "Business Domain"
        },
        {
          "id": "873154228414291969",
          "level": 3,
          "name_ch": "Business Object",
          "name_en": "Business Object"
        }
      ]
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
