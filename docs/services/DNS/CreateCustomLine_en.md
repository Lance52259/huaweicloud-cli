# CreateCustomLine

This API is used to create a custom line.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/customlines`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ip_segments.[N]
    required    array<string>    body    IP address range. Use hyphens (-) to separate IP addresses. The smaller IP address is placed before the larger IP address. IP address ranges cannot overlap. If there is only one IP address, set this parameter to **IP1-IP1**. Only IPv4 addresses are supported. You can specify a maximum of 50 different IP address ranges.
  --name
    required    string    body    Custom line name. The value contains 1 to 80 characters. Only letters, digits, hyphens (-), underscores (_), and periods (.) are allowed. The name of each resolution line must be unique in an account.
  --description
    optional    string    body    Custom line description. The value can contain a maximum of 255 characters and is left blank by default.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DNS CreateCustomLine --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreateCustomLine --skeleton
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
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DNS CreateCustomLine --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Custom line description.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "created_at": "2019-04-10T12:03:17.827",
  "description": "123",
  "ip_segments": [
    "1.1.1.1-1.1.1.1",
    "1.1.1.2-1.1.1.3"
  ],
  "line_id": "custom_2ce45ef669fc87870169fcbada7a0007",
  "name": "customline",
  "status": "PENDING_CREATE",
  "updated_at": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
