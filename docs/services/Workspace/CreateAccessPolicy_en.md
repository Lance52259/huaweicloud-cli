# CreateAccessPolicy

Creates an access policy.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v2/{{project_id}}/access-policy`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace CreateAccessPolicy --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace CreateAccessPolicy --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "policy": {
      "access_control_type": "ACCESS_TYPE",
      "blacklist_type": "INTERNET",
      "ip_list": [
        {
          "ip_address": "string",
          "subnet_mask": "string"
        }
      ],
      "ip_total_count": 0,
      "is_block_all": true,
      "is_enable": true,
      "policy_name": "string"
    },
    "policy_objects_list": [
      {
        "object_id": "string",
        "object_name": "string",
        "object_type": "USER"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace CreateAccessPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
