# ListVpnAccessPolicies

This API is used to query the VPN access policy list.

- Service: VPN (VPN)
- API Version: v5
- Request: `GET /v5/{{project_id}}/p2c-vpn-gateways/vpn-servers/{{vpn_server_id}}/access-policies`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --vpn_server_id
    required    string    path    Specifies the ID of a VPN server.
  --limit
    optional    integer    query    Specifies the number of records returned on each page during pagination query.
  --marker
    optional    string    query    The value is the creation time of the last resource record on the previous page. If this parameter is left blank, the first page is queried. This parameter must be used together with **limit**.
```

## Examples

```bash
hcloud VPN ListVpnAccessPolicies --cli-profile=profileName --project_id=value --vpn_server_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  access_policies
    array    Indicates VPN access policy information.
  access_policies.created_at
    string    Specifies the creation time.
  access_policies.description
    string    Specifies access policy description.
  access_policies.dest_ip_cidrs
    array    Specifies the destination CIDR block list.
  access_policies.id
    string    Specifies the ID of an access policy.
  access_policies.name
    string    Specifies the name of an access policy.
  access_policies.type
    string    Access policy type
  access_policies.updated_at
    string    Specifies the update time.
  access_policies.user_group_id
    string    Specifies the ID of the associated user group.
  access_policies.user_group_name
    string    Specifies the name of the associated user group.
  page_info
    string    -
  page_info.current_count
    integer    Specifies the number of resources in the list.
  page_info.next_marker
    string    Specifies the marker of the next page. The value is the time when the last resource in the last query response was created.
  request_id
    string    Specifies a request ID.
  total_count
    integer    Indicates the total number of resources.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_policies": [
    {
      "created_at": "2023-02-08T02:39:50.032Z",
      "description": "string",
      "dest_ip_cidrs": [
        "string"
      ],
      "id": "string",
      "name": "string",
      "type": "string",
      "updated_at": "2023-02-08T02:39:50.032Z",
      "user_group_id": "string",
      "user_group_name": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  },
  "request_id": "string",
  "total_count": 0
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
