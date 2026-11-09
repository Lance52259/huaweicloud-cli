# UpdateIpGroup

This API is used to update an IP address group.

- Service: GA (GA)
- API Version: v1
- Request: `PUT /v1/ip-groups/{{ip_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ip_group_id
    required    string    path    Specifies the ID of the IP address group.
  --ip_group.description
    optional    string    body    Describes the IP address group. The value can contain 0 to 255 characters and cannot contain <>.
  --ip_group.name
    optional    string    body    Specifies the name of the IP address group. The name can contain 1 to 64 characters. Only letters, digits, and hyphens (-) are allowed.
```

## Examples

```bash
hcloud GA UpdateIpGroup --cli-profile=profileName --ip_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  ip_group.id
    string    Specifies the ID of the IP address group.
  ip_group.name
    string    Specifies the name of the IP address group.
  ip_group.description
    string    Describes the IP address group.
  ip_group.status
    string    Specifies the provisioning status. The value can be one of the following:
    - **ACTIVE**: The resource is running.
    - **PENDING**: The status is to be determined.
    - **ERROR**: Failed to create the resource.
    - **DELETING**: The resource is being deleted.
  ip_group.ip_list.[N].cidr
    string    Specifies the CIDR block in the IP address group.
  ip_group.ip_list.[N].description
    string    Describes the CIDR block in the IP address group.
  ip_group.ip_list.[N].created_at
    string    Specifies the time when the resource was created.
  ip_group.associated_listeners.[N].listener_id
    string    Specifies the listener ID.
  ip_group.associated_listeners.[N].type
    string    Specifies the access control policy type. The value can be one of the following:
    - BLACK: blacklist
    - WHITE: whitelist
  ip_group.created_at
    string    Specifies the time when the resource was created.
  ip_group.updated_at
    string    Specifies the time when the resource was updated.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ip_group": {
    "associated_listeners": [
      {
        "listener_id": "1b11747a-b139-492f-9692-2df0b1c87193",
        "type": "BLACK"
      }
    ],
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "ip-group description",
    "id": "e8996cd6-28cf-4ff2-951e-fa8ac895a6cd",
    "ip_list": [
      {
        "cidr": "127.0.0.0/24",
        "created_at": "2019-01-08T01:21:37.151Z",
        "description": "cidr description"
      }
    ],
    "name": "ip-group-name",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
