# ListSecuritySensitiveDataOverviews

This API is used to query the sensitive data discovery result overview by category and security level.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/security/sensitive-data/result/overview`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    workspace message
  --cluster_name
    optional    string    query    cluster name
  --database_name
    optional    string    query    database name
  --datasource
    optional    string    query    Data source type
    * Hive
    * GaussDB(DWS)
    * DLI
  --schema_name
    optional    string    query    Schema name
  --table_name
    optional    string    query    table name
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ListSecuritySensitiveDataOverviews --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ListSecuritySensitiveDataOverviews --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_name": "value",
    "database_name": "value",
    "datasource": "value",
    "schema_name": "value",
    "table_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ListSecuritySensitiveDataOverviews --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  secrecy_level_statistics.[N].secrecy_level_id
    string    Security level ID
  secrecy_level_statistics.[N].secrecy_level_name
    string    Security level name
  secrecy_level_statistics.[N].secrecy_level_number
    integer    Security level No.
  secrecy_level_statistics.[N].count
    integer    Number of sensitive fields of the current security level
  category_statistics.[N].root_id
    string    ID of the root node of the current category
  category_statistics.[N].parent_id
    string    ID of the parent node of the current category
  category_statistics.[N].category_id
    string    Category ID
  category_statistics.[N].category_name
    string    Category name
  category_statistics.[N].category_path
    string    Category path
  category_statistics.[N].count
    integer    Number of sensitive fields of the current category
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "category_statistics": [
    {
      "category_id": "07500201b1734a459896b80a8fd7fa59",
      "category_name": "test1",
      "category_path": "test1",
      "children": [
        {
          "category_id": "028c98f833d14109906a4a2a27a87547",
          "category_name": "test5",
          "category_path": "test1/test5",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        },
        {
          "category_id": "13e9eeb0d0ed4de88c1df3262f9b333c",
          "category_name": "test3",
          "category_path": "test1/test3",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        },
        {
          "category_id": "4603eaff332544e4858fa7f328ecea2a",
          "category_name": "test6",
          "category_path": "test1/test6",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        },
        {
          "category_id": "5b46ec0ffc9249b59b9bcb4db2a276bf",
          "category_name": "test2",
          "category_path": "test1/test2",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        },
        {
          "category_id": "b82cb60a51ef47d8a1585cc1f1a75612",
          "category_name": "test4",
          "category_path": "test1/test4",
          "children": [],
          "count": 0,
          "parent_id": "07500201b1734a459896b80a8fd7fa59",
          "root_id": "07500201b1734a459896b80a8fd7fa59"
        }
      ],
      "count": 4,
      "parent_id": "-1",
      "root_id": "07500201b1734a459896b80a8fd7fa59"
    }
  ],
  "secrecy_level_statistics": [
    {
      "count": 6,
      "secrecy_level_id": "8a948048831b060101831b2ee3be0000",
      "secrecy_level_name": "testSecrecyLevel01",
      "secrecy_level_number": 2
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
