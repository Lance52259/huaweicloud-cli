# ListInstanceStatus

This API is used to query the statuses of all dedicated WAF instances.

- Service: WAF (WAF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/premium-waf/instance/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --instance_ids
    optional    array<string>    query    **Definition**
    Name of the dedicated WAF instance for fuzzy query.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --page
    optional    integer    query    **Definition**
    Page number of the data to be returned in a query.
    **Constraints**
    N/A
    **Range**
    The valid range of **page** depends on the total data volume and the value of **pagesize**. The value cannot be greater than the total number of pages.
    **Default Value**
    1
  --pagesize
    optional    integer    query    **Definition**
    Number of results per page in a query.
    **Constraints**
    N/A
    **Range**
    [0, Total data volume]
    **Default Value**
    10
  --run_status
    optional    integer    query    **Definition**
    Instance status.
    **Constraints**
    N/A
    **Range**
    - **0**: creating
    - **1**: running
    - **2**: deleting
    - **3**: deleted
    - **4**: creation failed
    - **5**: frozen
    - **6**: abnormal
    - **7**: updating
    - **8**: update failed
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF ListInstanceStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF ListInstanceStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "instance_ids": [
      "value1"
    ],
    "page": 1,
    "pagesize": 1,
    "run_status": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF ListInstanceStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  purchased
    boolean    Whether a dedicated engine has been purchased.
  total
    integer    Total number.
  items.[N].id
    string    Instance ID.
  items.[N].instance_name
    string    Instance name.
  items.[N].status
    integer    **Definition**
    Instance billing status.
    **Constraints**
    N/A
    **Range**
    - **-1**: unsubscribed
    - **0**: normal
    - **1**: frozen
    - **2**: terminated
    - **3**: restricted
    **Default Value**
    N/A
  items.[N].run_status
    integer    **Definition**
    Instance status.
    **Constraints**
    N/A
    **Range**
    - **0**: creating
    - **1**: running
    - **2**: deleting
    - **3**: deleted
    - **4**: creation failed
    - **5**: frozen
    - **6**: abnormal
    - **7**: updating
    - **8**: update failed
    **Default Value**
    N/A
  items.[N].access_status
    integer    **Definition**
    Instance access status.
    **Constraints**
    N/A
    **Range**
    - **0**: inaccessible
    - **1**: accessible
    - **2**: DNS resolution error
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "items": [
    {
      "access_status": 0,
      "id": "id_a5e73ee6dd7a",
      "instance_name": "instance_name_f436e2bbd146",
      "run_status": 0,
      "status": 0
    }
  ],
  "purchased": true,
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
