# SaveAsParameterConfigTemplate

Instance parameter group saved as a parameter group template.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations/{{config_id}}/save`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn 
    - en-us
    
    **Default Value**:
    en-us
  --config_id
    required    string    path    Parameter Template ID.
  --description
    optional    string    body    Description of saving parameter group template.
  --name
    optional    string    body    Name of the parameter group template saved.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": 8.21,
    "name": {
      "failed_login_attempts": "paramTemplate-1015"
    }
  },
  "path": {
    "config_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss SaveAsParameterConfigTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  config_id
    string    Parameter group template ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "config_id": "555a65f55388407b82dee93829667052pr14"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
