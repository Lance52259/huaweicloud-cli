# CopyConfigurations

This API is used to replicate a parameter template.

- Service: GaussDB (GaussDB)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations/{{configuration_id}}/copy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Request language type. The default value is **en-us**.
    **Range**
    - en-us
    - zh-cn
  --configuration_id
    required    string    path    Parameter template ID.
    
    To obtain the value, see [Querying Parameter Templates] (https://support.huaweicloud.com/intl/en-us/api-taurusdb/ListGaussMySqlConfigurations.html).
    
    After the request is processed, the value of **id** in the response body is the value of **configuration_id**.
  --name
    required    string    body    Name of a parameter template generated after replication.
    
    The template name can contain 1 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), underscores (_), and periods (.) are allowed.
  --description
    optional    string    body    Description of a parameter template generated after replication. This parameter is left blank by default.
    
    The description can contain a maximum of 256 characters. It cannot contain carriage returns or any of the following special characters: >!<"&'=
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDB CopyConfigurations --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDB CopyConfigurations --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "name": "string"
  },
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDB CopyConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration_id
    string    Parameter template ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration_id": "7b4e07852bd54016906e89461b3182cdpr02"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
