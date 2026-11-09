# CreateTemplate

This API is used to create an RFS template.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/rgc/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --template_name
    required    string    body    Template name.
  --template_type
    required    string    body    Template type, either preset or custom.
  --template_body
    optional    string    body    Template content.
  --template_description
    optional    string    body    Template description.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud RGC CreateTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud RGC CreateTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "template_body": "string",
    "template_description": "string",
    "template_name": "string",
    "template_type": "predefined"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud RGC CreateTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  template_id
    string    Template ID.
  template_version
    string    Template version.
  template_name
    string    Template name.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "template_id": "string",
  "template_name": "string",
  "template_version": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
