# CreateLink

This API is used to create a link.

- Service: CDM (CDM)
- API Version: v1
- Request: `POST /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/link`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --validate
    optional    string    query    When the parameter is set to **true**, the API only validates whether the parameters are correctly configured, but does not create any link.
  --links.[N].connector-name
    required    string    body    Connector name. The mappings between the connectors and links are as follows:<ul><li>**generic-jdbc-connector**: link to a relational database</li><li>**obs-connector**: OBS link</li><li>**hdfs-connector**: HDFS link</li><li>**hbase-connector**: HBase or CloudTable link</li><li>**hive-connector**: Hive link</li><li>**ftp-connector/sftp-connector**: link to an FTP or SFTP server</li><li>**mongodb-connector**: MongoDB link</li><li>**redis-connector**: Redis or DCS link</li><li>**kafka-connector**: Kafka link</li><li>**dis-connector**: DIS link</li><li>**elasticsearch-connector**: Elasticsearch or CSS link</li><li>**dli-connector**: DLI link</li><li>**http-connector**: HTTP or HTTPS link. This type of link does not have parameters.</li><li>**dms-kafka-connector**: DMS Kafka link</li></ul>
  --links.[N].link-config-values.configs.[N].inputs.[N].name
    required    string    body    Parameter name
  --links.[N].link-config-values.configs.[N].inputs.[N].value
    required    object    body    Parameter value
  --links.[N].link-config-values.configs.[N].name
    required    string    body    Configuration name. The value is **fromJobConfig** for a source job, **toJobConfig** for a destination job, and **linkConfig** for a link.
  --links.[N].name
    required    string    body    Link name
  --links.[N].creation-date
    optional    integer    body    Time when the link was created
  --links.[N].creation-user
    optional    string    body    User who created the link
  --links.[N].enabled
    optional    boolean    body    Whether to activate the link. The default value is **true**.
  --links.[N].id
    optional    integer    body    Link ID
  --links.[N].link-config-values.configs.[N].id
    optional    integer    body    Configuration ID
  --links.[N].link-config-values.configs.[N].inputs.[N].type
    optional    string    body    Value type
  --links.[N].link-config-values.configs.[N].type
    optional    string    body    Configuration type
  --links.[N].link-config-values.extended-configs.name
    optional    string    body    Name
  --links.[N].link-config-values.extended-configs.value
    optional    string    body    Value
  --links.[N].link-config-values.validators.[N]
    optional    array<string>    body    Validator
  --links.[N].update-date
    optional    integer    body    Time when the link was updated
  --links.[N].update-user
    optional    string    body    User who updated the link
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CDM CreateLink --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDM CreateLink --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "links": [
      {
        "connector-name": "generic-jdbc-connector",
        "creation-date": 1496654788622,
        "creation-user": "cdm",
        "enabled": true,
        "id": 1,
        "link-config-values": {
          "configs": [
            {
              "id": 79,
              "inputs": [
                {
                  "name": "fromJobConfig.schemaName",
                  "type": "STRING",
                  "value": "rf_database"
                }
              ],
              "name": "fromJobConfig",
              "type": "link"
            }
          ],
          "extended-configs": {
            "name": "string",
            "value": "string"
          },
          "validators": [
            {}
          ]
        },
        "name": "mysql_link",
        "update-date": 1496654788622,
        "update-user": "cdm"
      }
    ]
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "validate": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CDM CreateLink --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Link name
  validation-result.[N].linkConfig.[N].message
    string    Error message
  validation-result.[N].linkConfig.[N].status
    string    ERROR,WARNING
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": "rdb_link",
  "validation-result": [
    {}
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "code": "Cdm.0315",
  "errCode": "Cdm.0315",
  "externalMessage": "Link name [ftp_link] already exist or created by other user.",
  "message": "Link name [ftp_link] already exist or created by other user."
}
```
### Error response example (HTTP 500)

```json
{
  "validation-result": [
    {
      "linkConfig": [
        {
          "message": "Can't connect to the database with given credentials: The authentication type 12 is not supported. Check that you have configured the pg_hba.conf file to include the client's IP address or subnet, and that it is using an authentication scheme supported by the driver.",
          "status": "ERROR"
        }
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
