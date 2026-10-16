# ListProtectableResources

This API is used to query the list of resources that can be protected.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/premium-waf/host/protectable-resources/{{resource_type}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --region
    optional    string    header    **Definition**
    Region ID of the user.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --resource_type
    required    string    path    **Definition**
    Type of the resource to be protected. Currently, only **elb** is supported.
    **Constraints**
    N/A
    **Range**
    - elb
    
    **Default Value**
    elb
  --vpc_id
    optional    string    query    **Definition**
    ID of the VPC where the load balancer resides.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

```bash
hcloud WAF ListProtectableResources --cli-profile=profileName --project_id=value --resource_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  items.[N].loadbalancer_name
    string    **Definition**
    Load balancer name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].loadbalancer_id
    string    **Definition**
    Load balancer ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].domain_id
    string    **Definition**
    ID of the account to which the load balancer belongs.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].project_id
    string    **Definition**
    ID of the project where the load balancer is used.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].listeners.[N].name
    string    **Definition**
    Listener name.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].listeners.[N].id
    string    **Definition**
    Listener ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].listeners.[N].protocol
    string    **Definition**
    Protocol used by the listener.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].listeners.[N].protocol_port
    integer    **Definition**
    Port used by the listener.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].eips.[N].eip_id
    string    **Definition**
    EIP ID.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].eips.[N].eip_address
    string    **Definition**
    Elastic IP address.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].eips.[N].ip_version
    integer    **Definition**
    IP version.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  total
    integer    **Definition**
    Total number of resources that can be protected.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "eips": [
        {
          "eip_address": "215.252.12.161",
          "eip_id": "1a30a8ab-a784-4cff-9a33-f2b8f08147ee",
          "ip_version": 4
        }
      ],
      "listeners": [],
      "loadbalancer_id": "f852d5f8-3389-44cc-a149-638218a2db3e",
      "loadbalancer_name": "elb-b4d6"
    },
    {
      "eips": [
        {
          "eip_address": "100.95.157.22",
          "eip_id": "3c970c9d-04b6-4e85-befd-63a66f846ca7",
          "ip_version": 4
        }
      ],
      "listeners": [
        {
          "id": "63d7cafc-d038-4e53-9ad3-7ad5b7913a16",
          "name": "listener_HTTPS_550",
          "protocol": "HTTPS",
          "protocol_port": 550
        },
        {
          "id": "a1dbe63c-4893-4242-9b0e-b01a4e83df37",
          "name": 443,
          "protocol": "HTTPS",
          "protocol_port": 443
        },
        {
          "id": "f32f50fb-5814-43ba-810f-226dd16c9dc7",
          "name": 80,
          "protocol": "HTTP",
          "protocol_port": 80
        }
      ],
      "loadbalancer_id": "fc9ec130-17b8-41aa-9b2e-68ef3fd37d7f",
      "loadbalancer_name": "elb-49e8"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
