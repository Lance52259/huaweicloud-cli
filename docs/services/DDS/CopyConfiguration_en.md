# CopyConfiguration

This API is used to replicate a parameter template.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations/{{config_id}}/copy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --config_id
    required    string    path    ID of the parameter template to be replicated.
  --name
    required    string    body    Name of the replicated parameter template.
    The parameter template name can contain 1 to 64 characters. It can contain only letters, digits, hyphens (-), underscores (_), and periods (.).
  --description
    optional    string    body    Parameter template description.
    The value is left blank by default. The description must consist of a maximum of 256 characters and cannot contain the carriage return character or the following special characters: >!<"&'=
```

## Examples

```bash
hcloud DDS CopyConfiguration --cli-profile=profileName --project_id=value --config_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration_id
    string    ID of the replicated parameter template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration": {
    "configuration_id": "7b4e07852bd54016906e89461b3182cdpr02"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
