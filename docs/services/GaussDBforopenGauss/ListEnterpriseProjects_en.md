# ListEnterpriseProjects

This API is used to query the enterprise projects.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/enterprise-projects`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    
    **Default Value**:
    en-us
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    The value cannot be negative.
    **Range**:
    1–1000
    **Default Value**:
    100
  --name_keyword
    optional    string    query    **Definition**:
    Enterprise project name keyword.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --offset
    optional    integer    query    **Definition**:
    Index offset. The query starts from the next piece of data indexed by this parameter.
    **Constraints**:
    The value must be a non-negative integer.
    **Range**:
    N/A
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListEnterpriseProjects --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListEnterpriseProjects --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "name_keyword": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListEnterpriseProjects --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  enterprise_projects.[N].id
    string    **Definition**:
    Enterprise project ID.
    **Range**:
    N/A
  enterprise_projects.[N].name
    string    **Definition**:
    Enterprise project name.
    **Range**:
    N/A
  enterprise_projects.[N].description
    string    **Definition**:
    Enterprise project description.
    **Range**:
    N/A
  enterprise_projects.[N].status
    string    **Definition**:
    Enterprise project status.
    **Range**:
    - 1：enabled
    - 2：disabled
  enterprise_projects.[N].created_at
    string    **Definition**:
    Creation time, in UTC format. For example, 2018-05-18T06:49:06Z.
    **Range**:
    N/A
  enterprise_projects.[N].updated_at
    string    **Definition**:
    Modification time, in UTC format. For example, 2018-05-28T02:21:36Z.
    **Range**:
    N/A
  total_count
    integer    **Definition**:
    Total number of enterprise projects.
    **Range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "enterprise_projects": [
    {
      "created_at": "2018-05-18T06:49:06Z",
      "description": "auto_test description",
      "id": "6fbcf2f3-3164-4d32-9a3e-a8886dc38c24",
      "name": "auto_test",
      "status": "1",
      "updated_at": "2018-05-28T02:21:36Z"
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
