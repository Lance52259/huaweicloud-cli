# UpdateNotificationTemplate

This interface is used to modify a notification template by name.

- Service: LTS (LTS)
- API Version: v2
- Request: `PUT /v2/{{project_id}}/{{domain_id}}/lts/events/notification/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --domain_id
    required    string    path    Account ID. For details, see Obtaining Account IDs, Project IDs, Log Group IDs, and Log Stream IDs.（https://support.huaweicloud.com/api-lts/lts_api_0006.html）。
  --locale
    required    string    body    -
  --name
    required    string    body    -
  --source
    required    string    body    -
  --templates.[N].content
    required    string    body    -
  --templates.[N].sub_type
    required    string    body    -
  --desc
    optional    string    body    -
  --templates.[N].topic
    optional    string    body    -
  --type.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud LTS UpdateNotificationTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud LTS UpdateNotificationTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "desc": "value",
    "locale": "value",
    "name": "value",
    "source": "value",
    "templates": [
      {
        "content": "value",
        "sub_type": "value",
        "topic": "value"
      }
    ],
    "type": [
      {}
    ]
  },
  "path": {
    "domain_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud LTS UpdateNotificationTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  desc
    string    -
  locale
    string    -
  name
    string    -
  source
    string    -
  templates
    array    -
  templates.content
    string    -
  templates.sendType
    string    -
  templates.sub_type
    string    -
  templates.topic
    string    -
  templates.version
    string    -
  type
    array    -
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "desc": "string",
  "locale": "string",
  "name": "string",
  "source": "string",
  "templates": [
    {
      "content": "string",
      "sendType": "string",
      "sub_type": "string",
      "topic": "string",
      "version": "string"
    }
  ],
  "type": [
    "string"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "LTS.2016",
  "error_msg": "desc is invalid!"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "LTS.2016",
  "error_msg": "Failed to update notification template"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
