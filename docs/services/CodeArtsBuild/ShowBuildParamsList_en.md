# ShowBuildParamsList

Obtaining Parameter Types on the Task Editing Page

- Service: CodeArtsBuild (CodeArtsBuild)
- API Version: v3
- Request: `GET /v1/job/build-params`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud CodeArtsBuild ShowBuildParamsList --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Status.
  error
    object    Error.
  result.build_parameters.[N].name
    string    Parameter name.
  result.build_parameters.[N].title
    string    Name.
  result.build_parameters.[N].params.[N].name
    string    Parameter name.
  result.build_parameters.[N].params.[N].title
    string    Name.
  result.build_parameters.[N].params.[N].type
    string    Type.
  result.build_parameters.[N].params.[N].required
    boolean    This parameter is mandatory.
  result.build_parameters.[N].params.[N].constraints.[N].errormsg
    string    Error message.
  result.build_parameters.[N].params.[N].constraints.[N].type
    string    Type.
  result.build_parameters.[N].params.[N].constraints.[N].value
    string    Reference value.
  result.build_parameters.[N].params.[N].deletion
    boolean    Deletion.
  result.build_parameters.[N].params.[N].defaults
    boolean    Defaults.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": null,
  "result": {
    "build_parameters": [
      {
        "name": "hudson.model.StringParameterDefinition",
        "params": [
          {
            "constraints": [
              {
                "errormsg": "Enter a maximum of 128 characters.",
                "language": null,
                "region": null,
                "type": "maxLen",
                "value": "128"
              },
              {
                "errormsg": "Enter at least 1 character.",
                "language": null,
                "region": null,
                "type": "minLen",
                "value": "1"
              },
              {
                "errormsg": "Enter 1 to 128 characters. Only letters (not case-sensitive), digits, and underscores (_) are allowed.",
                "language": null,
                "region": null,
                "type": "regex",
                "value": "^[a-z0-9A-Z\\_]{1,128}$"
              }
            ],
            "defaults": false,
            "deletion": false,
            "name": "name",
            "required": true,
            "title": "Parameter",
            "type": "text"
          }
        ],
        "title": "String Parameters"
      }
    ]
  },
  "status": "success"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "CB.00060200",
  "error_msg": "Invalid param"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
