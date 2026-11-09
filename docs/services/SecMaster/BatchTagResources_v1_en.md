# BatchTagResources

This API is used to batch add tags for a specified instance.
TMS may use this API to batch manage service resource tags.
A resource can have a maximum of 20 tags.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/{{resource_type}}/{{resource_id}}/tags/create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --resource_id
    required    string    path    Resource ID.
  --resource_type
    required    string    path    Resource type.
  --sys_tags.[N].key
    optional    string    body    Key. The value can contain a maximum of 128 Unicode characters.
    The key complies with 3.1 KEY character set specifications.
  --sys_tags.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters.
    The value must comply with 3.2 VALUE character set specifications.
  --tags.[N].key
    optional    string    body    Key. The value can contain a maximum of 128 Unicode characters.
    The key complies with 3.1 KEY character set specifications.
  --tags.[N].value
    optional    string    body    Value. Each value can contain a maximum of 255 Unicode characters.
    The value must comply with 3.2 VALUE character set specifications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster BatchTagResources/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster BatchTagResources/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "sys_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "resource_id": "value",
    "resource_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster BatchTagResources/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 400)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "SecMaster.20011001",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
