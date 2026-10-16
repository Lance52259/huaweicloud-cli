# CreateAccessPolicy

Creates an access policy.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/access-policy`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --policy.access_control_type
    optional    string    body    Access control type, which defaults to **ACCESS_TYPE**.
    - **ACCESS_TYPE**: access type
    - **IP_WHITE_LIST**: IP address whitelist
  --policy.blacklist_type
    optional    string    body    Blacklist type. Currently, the blacklist supports only the Internet.
    * INTERNET: Internet
  --policy.ip_list.[N].ip_address
    optional    string    body    IP address.
  --policy.ip_list.[N].subnet_mask
    optional    string    body    Subnet mask.
  --policy.ip_total_count
    optional    integer    body    Total number of policies.
  --policy.is_block_all
    optional    boolean    body    Whether the IP address whitelist prohibits access from all IP addresses. If **is_enable** is set to **false**, this value cannot be changed. This value can be updated only separately.
  --policy.is_enable
    optional    boolean    body    Whether the IP address whitelist takes effect. This value can be updated only separately. This value has the highest priority. If this value is transferred, only the policy's activation status will be changed.
  --policy.policy_name
    optional    string    body    Policy name.
  --policy_objects_list.[N].object_id
    optional    string    body    ID of an object in the blacklist.
  --policy_objects_list.[N].object_name
    optional    string    body    Object name This parameter will not be verified later.
  --policy_objects_list.[N].object_type
    optional    string    body    Object type
    * USER: user
    * USERGROUP: user group
```

## Examples

1. Run `hcloud Workspace CreateAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateAccessPolicy --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "policy": {
      "access_control_type": "value",
      "blacklist_type": "value",
      "ip_list": [
        {
          "ip_address": "value",
          "subnet_mask": "value"
        }
      ],
      "ip_total_count": 1,
      "is_block_all": true,
      "is_enable": true,
      "policy_name": "value"
    },
    "policy_objects_list": [
      {
        "object_id": "value",
        "object_name": "value",
        "object_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CreateAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
