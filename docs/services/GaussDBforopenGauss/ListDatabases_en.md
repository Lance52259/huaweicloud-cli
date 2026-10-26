# ListDatabases

This API is used to query details about databases of a specified DB instance.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/databases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language.
  --instance_id
    required    string    path    Instance ID.
  --limit
    optional    integer    query    Number of records displayed on each page. Value range: **1** to **100**. Default value: **10**.
  --offset
    optional    integer    query    Offset, which is the position where the query starts. The value must be greater than or equal to **0** (default value).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListDatabases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListDatabases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  databases.[N].name
    string    Database name.
  databases.[N].owner
    string    Database owner.
  databases.[N].character_set
    string    Character set used by the database, such as **UTF8**.
  databases.[N].collate_set
    string    Database collation, such as **en_US.UTF-8**.
  databases.[N].size
    string    Database size, in MB.
  databases.[N].datctype
    string    Classification of characters used by the database, such as **en_US.UTF-8**.
  databases.[N].compatibility_type
    string    Compatible database types, such as **GaussDB**.
  total_count
    integer    Total number of databases.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "databases": [
    {
      "character_set": "UTF8",
      "collate_set": "en_US.UTF-8",
      "compatibility_type": "GaussDB",
      "datctype": "en_US.UTF-8",
      "name": "rds-test",
      "owner": "root",
      "size": "14 MB"
    },
    {
      "character_set": "UTF8",
      "collate_set": "en_US.UTF-8",
      "compatibility_type": "GaussDB",
      "datctype": "en_US.UTF-8",
      "name": "testdb1",
      "owner": "root",
      "size": "14 MB"
    },
    {
      "character_set": "UTF8",
      "collate_set": "en_US.UTF-8",
      "compatibility_type": "GaussDB",
      "datctype": "en_US.UTF-8",
      "name": "tt",
      "owner": "root",
      "size": "14 MB"
    }
  ],
  "total_count": 3
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
