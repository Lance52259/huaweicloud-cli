# ExportDesignModelTableDdl

Exports DDL statements of a specified table based on the model ID.

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v2/{{project_id}}/design/workspaces/{{model_id}}/export`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace
    required    string    header    Workspace ID. For details about how to obtain the workspace ID, see [Instance ID and Workspace ID](dataartsstudio_02_0350.xml).
  --X-Project-Id
    optional    string    header    Project ID. For details about how to obtain the project ID, see [Project ID and Account ID](projectid_accountid.xml).
    
    This parameter is mandatory for API requests that use AK/SK authentication in multi-project scenarios.
  --model_id
    required    string    path    ID of the relational model, which is a string. The value of **model_id** can be obtained from the API used to [obtain a model](ListWorkspaces.xml).
  --tb_names
    optional    array<string>    query    Name of the table to be exported.
  --with_db
    optional    boolean    query    The exported DDL package does not contain the database name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DataArtsStudio ExportDesignModelTableDdl --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DataArtsStudio ExportDesignModelTableDdl --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "model_id": "value",
    "project_id": "value"
  },
  "query": {
    "tb_names": [
      "value1"
    ],
    "with_db": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DataArtsStudio ExportDesignModelTableDdl --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.value
    string    DDL statement of the table exported from the API
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "value": "CREATE TABLE IF NOT EXISTS ${database}.class (\n        class_id BIGINT  NOT NULL  comment '1111',\n        class_name VARCHAR(1024)  NOT NULL  comment '2222',\n        teacher VARCHAR(255)  comment '3333'\n,\nPRIMARY KEY(class_id)\n);\nALTER TABLE ${database}.pd_test COMMENT' None';\nCREATE TABLE IF NOT EXISTS ${database}.logic_{}$A_2 (\n        id VARCHAR(255)\n);\nALTER TABLE ${database}.logic_{}$A_2 COMMENT 'aaa';"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "data": {},
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
