# ListSpecifiedVersionDetails

This API is used to query the version of a VPC Endpoint API.

- Service: VPCEP (VPCEP)
- API Version: v1
- Request: `GET /{{version}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --version
    required    string    path    Specifies the version number to be queried.
    The value starts with v, for example, v1. If this parameter is left blank, versions of all VPCEP APIs are queried.
```

## Examples

```bash
hcloud VPCEP ListSpecifiedVersionDetails --cli-profile=profileName --version=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  version.status
    string    Specifies the version status.● CURRENT: indicates a primary version.● SUPPORT: indicates an earlier version which is still supported.  ● DEPRECATED: indicates deprecated version which may be deleted later.
  version.id
    string    Specifies the API version ID.
  version.updated
    string    Specifies the time the API version was released. The applied UTC time format is YYYY-MMDDTHH:MM:SSZ.
  version.version
    string    Specifies the supported version number.
  version.min_version
    string    Specifies the supported microversion number. If the APIs do not support microversions, the parameter is left blank.
  version.links.[N].href
    string    Specifies the reference address of the current API version.
  version.links.[N].type
    string    Specifies the MIME type of the request body. The value is application/json.
  version.links.[N].rel
    string    Specifies the relationship between the current API version and the referenced address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"version\":{\n    {\n      \"updated\":\"2018-09-30T00:00:00Z\",\n      \"version\":\"1\",\n      \"min_version\":\"\",\n      \"status\":\"CURRENT\",\n      \"id\":\"v1\",\n      \"links\":[\n        {\n          \"href\":\"https://{vpcep_uri}/v1\",\n          \"type\":\"application/json\",\n          \"rel\":\"self\"\n        }\n      ]\n    }\n  }\n}"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
