# UpdateCustomLine

This API is used to modify a custom line.

- Service: DNS (DNS)
- API Version: v2
- Request: `PUT /v2.1/customlines/{{line_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --line_id
    required    string    path    Custom line ID
  --description
    optional    string    body    Custom line description. The value can contain a maximum of 255 characters.
  --ip_segments.[N]
    optional    array<string>    body    IP address range. Use hyphens (-) to separate IP addresses. The smaller IP address is placed before the larger IP address. IP address ranges cannot overlap. If there is only one IP address, set this parameter to **IP1-IP1**. Only IPv4 addresses are supported.
  --name
    optional    string    body    Custom line name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS UpdateCustomLine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS UpdateCustomLine --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "string",
    "ip_segments": [
      {}
    ],
    "name": "string"
  },
  "path": {
    "line_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS UpdateCustomLine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  line_id
    string    Resolution line ID.
  name
    string    Custom line name.
  ip_segments.[N]
    array<string>    IP address range.
  created_at
    string    The creation time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
  updated_at
    string    The update time.
    Format: *yyyy-MM-dd'T'HH:mm:ss.SSS*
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
    string    Custom line.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created_at": "2019-04-10T12:03:17.827",
  "description": "1234",
  "ip_segments": [
    "1.1.1.1-1.1.1.1",
    "1.1.1.2-1.1.1.3"
  ],
  "line_id": "custom_2ce45ef669fc87870169fcbada7a0007",
  "name": "customline",
  "status": "PENDING_UPDATE",
  "updated_at": "2019-04-10T12:03:17.827"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
