# UpdateLineGroups

This API is used to modify a line group. This API is not available in some regions. To use this API, submit a service ticket.

- Service: DNS (DNS)
- API Version: v2
- Request: `PUT /v2.1/linegroups/{{linegroup_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --linegroup_id
    required    string    path    Line group ID
  --lines.[N]
    required    array<string>    body    Line list.
  --name
    required    string    body    Line group name.
    The name cannot be the same as that of any custom line or the preconfigured line name.
    
    The name can contain 1 to 64 characters. Only letters, digits, underscores (_), hyphens (-), and periods (.) are allowed.
  --description
    optional    string    body    Line group description. The value can contain a maximum of 255 characters and is left blank by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS UpdateLineGroups --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS UpdateLineGroups --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "lines": [
      {}
    ],
    "name": "string"
  },
  "path": {
    "linegroup_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS UpdateLineGroups --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  name
    string    Line group name.
  lines.[N]
    array<string>    List of lines contained in a line group (resolution line IDs are used here).
  status
    string    **Definition**
    Resource status.
    **Range**
    - ACTIVE: Normal
    - PENDING_CREATE: Creating
    - PENDING_UPDATE: Updating
    - PENDING_DELETE: Deleting
    - PENDING_FREEZE: Freezing
    - FREEZE: Frozen
    - ERROR: Failed
  description
    string    Line group description.
  line_id
    string    Line group ID
  created_at
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  updated_at
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created_at": "2019-07-29T08:41:38.096",
  "description": "456",
  "line_id": "lgroup_ff8080826c33046a016c3ce46a3322cf",
  "lines": [
    "ST",
    "LA"
  ],
  "name": "linegroup",
  "status": "PENDING_UPDATE",
  "updated_at": "2019-07-29T09:19:40.364"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
