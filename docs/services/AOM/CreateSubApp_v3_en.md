# CreateSubApp

This API is used to add a sub-application.

- Service: AOM (AOM)
- API Version: v3
- Request: `POST /v1/sub-applications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --model_id
    required    string    body    Application or sub-application ID, which can contain up to 36 characters. Only letters and digits are allowed.
  --model_type
    required    string    body    Application or sub-application. Options: APPLICATION and SUB_APPLICATION. The value is case-insensitive.
  --name
    required    string    body    Sub-application name, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --description
    optional    string    body    Description, which can contain up to 255 characters.
  --display_name
    optional    string    body    Display name of a sub-application, which can contain 2 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud AOM CreateSubApp/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud AOM CreateSubApp/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "display_name": "string",
    "model_id": "string",
    "model_type": "APPLICATION",
    "name": "string"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud AOM CreateSubApp/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "id": "ebac72344bf24500b4f05651cf99e519"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
