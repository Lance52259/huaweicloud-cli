# CreatePtr

This API is used to create a PTR record for an EIP.

- Service: DNS (DNS)
- API Version: v2
- Request: `POST /v2.1/ptrs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --ptrdnames.[N]
    required    array<string>    body    List of domain names of the PTR record. A maximum of 10 domain names are allowed.
  --description
    optional    string    body    Descriptions about the PTR record
  --enterprise_project_id
    optional    string    body    ID of the enterprise project associated with the PTR record. The value can contain a maximum of 36 characters. The default value is **0**.
  --publicip.id
    optional    string    body    EIP ID
  --publicip.region
    optional    string    body    Region to which the EIP belongs
  --tags.[N].key
    optional    string    body    **Definition**
    The tag key.
    **Range**
    - Cannot be left blank.
    - Must be unique for each resource.
    - Contains up to 128 characters.
    - Cannot start or end with a space, or start with **_sys_**. Only letters, digits, spaces, and the following special characters are allowed: _.:=+-@
  --tags.[N].value
    optional    string    body    **Definition**
    The tag value.
    **Range**
    - Can be left blank.
    - Can contain a maximum of 255 characters.
    - Only letters, digits, spaces, and the following special characters are allowed: _.:/=+-@
  --ttl
    optional    integer    body    PTR record caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied. The value ranges from **1** to **2147483647**.
```

## Examples

1. Run `hcloud DNS CreatePtr --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DNS CreatePtr --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "ptrdnames": [
      {}
    ],
    "publicip": {
      "id": "value",
      "region": "value"
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "ttl": 1
  }
}
```

```bash
hcloud DNS CreatePtr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 202) fields:

```text
  publicip.region
    string    Region to which the EIP belongs
  publicip.id
    string    EIP ID
  publicip.address
    string    EIP
  ptrdnames.[N]
    array<string>    List of domain names of the PTR record. A maximum of 10 domain names are allowed.
  id
    string    PTR record ID
  description
    string    Descriptions about the PTR record
  ttl
    integer    PTR record caching duration (in seconds) on a local DNS server. The longer the duration is, the slower the update will be applied.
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
    - ILLEGAL: Frozen due to violations
    - POLICE: Frozen due to security reasons
    - ERROR: Failed
  links.self
    string    **Definition**
    The link to the current page.
    **Range**
    N/A
  links.next
    string    **Definition**
    The link to the next page.
    **Range**
    N/A
  enterprise_project_id
    string    ID of the enterprise project associated with the PTR record. The value can contain a maximum of 36 characters.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "enterprise_project_id": 0,
  "id": "9a175b97889f2f3501889fa3a8a66ed0",
  "links": {
    "self": "https://Endpoint/v2.1/ptrs/9a175b97889f2f3501889fa3a8a66ed0"
  },
  "ptrdnames": [
    "www.example.com.",
    "mail.example.com."
  ],
  "publicip": {
    "address": "215.255.1.80",
    "id": "a1645603-9814-44f9-ba19-1c565af9eb81",
    "region": "xxx"
  },
  "status": "PENDING_CREATE",
  "ttl": 300
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
