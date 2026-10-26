# ListOrganizationTree

Query the organization structure.

- Service: CFW (CFW)
- API Version: v1
- Request: `GET /v1/{{project_id}}/system/multi-account/organization-tree`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --fw_instance_id
    required    string    query    **Definition**
    Firewall ID. It is a unique ID generated after a firewall instance is created. You can obtain the firewall ID by referring to [Obtaining a Firewall ID](cfw_02_0028.xml).
    **Constraints**
    N/A
    **Range**
    32-bit UUID.
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of records that can be returned.
    **Constraints**
    N/A
    **Range**
    1-2000
    **Default Value**
    2000
  --marker
    optional    string    query    **Definition**
    Pagination marker.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --parent_id
    optional    string    query    **Definition**
    Unique ID of the parent node (root or OU).
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CFW ListOrganizationTree --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CFW ListOrganizationTree --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fw_instance_id": "value",
    "limit": 1,
    "marker": "value",
    "parent_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CFW ListOrganizationTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].delegated
    boolean    **Definition**
    Added or not.
    **Range**
    N/A
  data.[N].id
    string    **Definition**
    Unique ID of an account.
    **Range**
    N/A
  data.[N].name
    string    **Definition**
    Account name.
    **Range**
    N/A
  data.[N].org_type
    string    **Definition**
    Organization node type.
    **Range**
    account
  data.[N].parent_id
    string    **Definition**
    Unique ID of the parent node (root or OU).
    **Range**
    N/A
  data.[N].urn
    string    **Definition**
    Uniform resource name (URN) of an account.
    **Range**
    N/A
  marker
    string    **Definition**
    Pagination marker.
    **Range**
    N/A
  total
    integer    **Definition**
    Total number.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "delegated": false,
      "id": "ou-5685cxqjfngoh898df28jm736x4ugvb2",
      "name": "test1",
      "org_type": "unit",
      "parent_id": "ou-xuyegm9ace9gqucy2sdlw821r22s2xo0",
      "urn": "organizations::52d4c977dc834434920af54060d74af4:ou:o-r0b4bh2jcr1ke7yn70uhwlp5d0ktwisb/ou-5685cxqjfngoh898df28jm736x4ugvb2"
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "CFW.00200003",
  "error_msg": "Parameter error."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
