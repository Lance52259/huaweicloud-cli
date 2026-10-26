# ListOrganizationTree

This API is used to query an account organization.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/setting/account/organization-tree`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Security-Token
    optional    string    header    **Definition**
    Specifies the security token (session token) of your temporary security credentials. If a temporary security credential is used, this header is required.
    **Constraints**
    N/A
    **Range**
    The value contains 1 to 2,048 characters.
    **Default Value**
    N/A
  --region
    optional    string    header    **Definition**
    Region ID, which is used to query assets in the required region. For details about how to obtain a region ID, see [Obtaining a Region ID](hss_02_0026.xml).
    **Constraints**
    N/A
    **Range**
    The value can contain 1 to 128 characters.
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --is_refresh
    optional    boolean    query    **Definition**
    Whether to ignore the local cache and forcibly synchronize the latest organization tree information from the organization service.
    **Constraints**
    No restrictions. You can choose whether to forcibly synchronize information as required.
    **Range**
    **true** (forcible synchronization), **false** (The local cache is used. This is the default value.)
    **Default Value**
    false
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ListOrganizationTree --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ListOrganizationTree --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "enterprise_project_id": "value",
    "is_refresh": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ListOrganizationTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    **Definition**
    Total number.
    **Range**
    The value range is 0 to 2,147,483,647.
  data_list.[N].parent_id
    string    **Definition**
    Unique ID of the parent node of the current organization node, which is used to identify the hierarchy of the organization tree. (The parent ID of the root node is usually 0 or null).
    **Range**
    The value is a string of 1 to 64 characters and must comply with the naming rule of the platform organization node ID.
  data_list.[N].id
    string    **Definition**
    Unique ID of an organization tree node, which uniquely identifies an organization node.
    **Range**
    The value is a string of 1 to 64 characters and complies with the naming rules of the platform organization node ID (for example, UUID or numbers).
  data_list.[N].urn
    string    **Definition**
    URN of an organization node, which uniquely identifies an organization resource across services.
    **Range**
    A string that complies with the naming rules of the platform URN, containing 1 to 256 characters. The format is organizations::{management_account_id}:xxxxx:{org_id}/xxxxxxxx.
  data_list.[N].name
    string    **Definition**
    Name of an organization node (which may be the name of an organization unit or account corresponding to **org_type**).
    **Range**
    The value can contain 1 to 64 characters, including letters, numbers, hyphens (-), and underscores (_). It cannot start or end with a special character.
  data_list.[N].org_type
    string    **Definition**
    Type of the node (OU or account).
    **Range**
    **unit** (OU), **account** (account)
  data_list.[N].delegated
    boolean    **Definition**
    Whether the authorization of an organization node (OU or account) is complete.
    **Range**
    **true** (authorized, no need to be authorized again) or **false** (unauthorized, need to be authorized before being used)
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "delegated": true,
      "id": "6a321faa6e6c4a18b5bf19dd954377b5",
      "name": "scc_test",
      "org_type": "account",
      "parent_id": "r-32rp34usb1n12d2sdk2cv2w7igod0lud",
      "urn": "organizations::6e5b687e10224a18af014e5d81bf9b3c:account:o-jbg8sokerqszi0zdo6vvaulwdsenonxz/6a321faa6e6c4a18b5bf19dd954377b5"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
