# ListL7policies

This API is used to query the forwarding policies. Filter query and pagination query are supported.

- Service: ELB (ELB)
- API Version: v2
- Request: `GET /v2/{{project_id}}/elb/l7policies`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    optional    string    query    Specifies whether requests are forwarded to another backend server group or redirected to an HTTPS listener. + **REDIRECT_TO_POOL**: Requests are forwarded to the backend server group specified by **redirect_pool_id**.+ **REDIRECT_TO_LISTENER**: Requests are redirected from the HTTP listener specified by **listener_id** to the HTTPS listener specified by **redirect_listener_id**.
  --admin_state_up
    optional    boolean    query    Specifies the administrative status of the forwarding policy. The value can be **true** or **false**. This parameter is reserved, and the default value is **true**.
  --description
    optional    string    query    Specifies supplementary information about the forwarding policy.
  --display_all_rules
    optional    boolean    query    Specifies whether to display all forwarding rules added to the forwarding policy. **false**: Forwarding rules will not be displayed, and only IDs are displayed. **true**: Forwarding rules will be displayed.
  --enterprise_project_id
    optional    string    query    Specifies the enterprise project ID. 
    + **all_granted_eps**: Resources in all enterprise projects are queried. 
    + **0**: resources in the default or specific enterprise project are queried.
  --id
    optional    string    query    Specifies the forwarding policy ID.
  --limit
    optional    integer    query    Specifies the number of forwarding policies on each page.
  --listener_id
    optional    string    query    Specifies the ID of the listener to which the forwarding policy is added.
  --marker
    optional    string    query    Specifies the ID of the forwarding policy from which pagination query starts, that is, the ID of the last forwarding policy on the previous page. If this parameter is not specified, resources on the first page will be queried.
  --name
    optional    string    query    Specifies the forwarding policy name.
  --page_reverse
    optional    boolean    query    Specifies the page direction. The value can be **true** or **false**, and the default value is **false**. The last page in the list requested with **page_reverse** set to **false** will not contain the "next" link, and the last page in the list requested with **page_reverse** set to **true** will not contain the "previous" link.
  --position
    optional    integer    query    Specifies the forwarding priority. The value ranges from **1** to **100**. This parameter is reserved and the default value is **100**.
  --provisioning_status
    optional    string    query    Specifies the provisioning status of the forwarding policy. The value can be **ACTIVE**, **PENDING_CREATE**, or **ERROR**. This parameter is reserved and the default value is **ACTIVE**.
  --redirect_listener_id
    optional    string    query    Specifies the ID of the listener to which the traffic is redirected.
  --redirect_pool_id
    optional    string    query    Specifies the ID of the backend server group to which traffic is forwarded.
  --redirect_url
    optional    string    query    Specifies the URL to which traffic is redirected. This parameter is reserved.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ELB ListL7policies/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ELB ListL7policies/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "admin_state_up": true,
    "description": "value",
    "display_all_rules": true,
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "listener_id": "value",
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "position": 1,
    "provisioning_status": "value",
    "redirect_listener_id": "value",
    "redirect_pool_id": "value",
    "redirect_url": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ELB ListL7policies/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  l7policies.[N].id
    string    Specifies the forwarding policy ID.
  l7policies.[N].name
    string    Specifies the forwarding policy name.
  l7policies.[N].rules.[N].id
    string    Specifies the resource ID.
  l7policies.[N].action
    string    Specifies whether requests are forwarded to another backend server group or redirected to an HTTPS listener. The value can be **REDIRECT_TO_POOL** or **REDIRECT_TO_LISTENER**.
  l7policies.[N].provisioning_status
    string    Specifies the provisioning status of the health check. This parameter is reserved. The default value is **ACTIVE**.
  l7policies.[N].tenant_id
    string    Specifies the ID of the project where the forwarding policy is used.
  l7policies.[N].project_id
    string    Specifies the ID of the project where the forwarding policy is used.
  l7policies.[N].admin_state_up
    boolean    Specifies the administrative status of the forwarding policy. This parameter is reserved. The default value is **true**.
  l7policies.[N].description
    string    Specifies supplementary information about the forwarding policy.
  l7policies.[N].listener_id
    string    Specifies the ID of the listener to which the forwarding policy is added.
  l7policies.[N].redirect_pool_id
    string    Specifies the ID of the backend server group to which the requests are forwarded. This parameter is valid only when **action** is set to **REDIRECT_TO_POOL**.
  l7policies.[N].redirect_listener_id
    string    Specifies the ID of the listener to which requests are forwarded. This parameter is valid only when **action** is set to **REDIRECT_TO_LISTENER**.
  l7policies.[N].redirect_url
    string    Specifies the URL to which the request is forwarded. This parameter is not available yet.
  l7policies.[N].position
    integer    Specifies the forwarding policy priority. The value ranges from **1** to **100**. This parameter is reserved.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "l7policies": [
    {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "description": "",
      "id": "5ae0e1e7-5f0f-47a1-b39f-5d4c428a1586",
      "listener_id": "26058b64-6185-4e06-874e-4bd68b7633d0",
      "name": "",
      "position": 2,
      "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "provisioning_status": "ACTIVE",
      "redirect_listener_id": null,
      "redirect_pool_id": "431a03eb-81bb-408e-ae37-7ce19023692b",
      "redirect_url": null,
      "rules": [
        {
          "id": "67d8a8fa-b0dd-4bd4-a85b-671db19b2ef3"
        },
        {
          "id": "f02b3bca-69d2-4335-a3fa-a8054e996213"
        }
      ],
      "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819"
    },
    {
      "action": "REDIRECT_TO_POOL",
      "admin_state_up": true,
      "description": "",
      "id": "6cfd9d89-1d7e-4d84-ae1f-a8c5ff126f72",
      "listener_id": "e1310063-00de-4867-ab55-ccac4d9db364",
      "name": "",
      "position": 1,
      "project_id": "a31d2bdcf7604c0faaddb058e1e08819",
      "provisioning_status": "ACTIVE",
      "redirect_listener_id": null,
      "redirect_pool_id": "59eebd7b-c68f-4f8a-aa7f-e062e84c0690",
      "redirect_url": null,
      "rules": [
        {
          "id": "f4499f48-de3d-4efe-926d-926aa4d6aaf5"
        }
      ],
      "tenant_id": "a31d2bdcf7604c0faaddb058e1e08819"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
