# ShowLink

This API is used to query a link.

- Service: CDM (CDM)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/clusters/{{cluster_id}}/cdm/link/{{link_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID
  --link_name
    required    string    path    Link name
```

## Examples

```bash
hcloud CDM ShowLink --cli-profile=profileName --project_id=value --cluster_id=value --link_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  links.[N].link-config-values.configs.[N].inputs.[N].name
    string    Parameter name
  links.[N].link-config-values.configs.[N].inputs.[N].value
    object    Parameter value
  links.[N].link-config-values.configs.[N].inputs.[N].type
    string    Value type
  links.[N].link-config-values.configs.[N].name
    string    Configuration name. The value is **fromJobConfig** for a source job, **toJobConfig** for a destination job, and **linkConfig** for a link.
  links.[N].link-config-values.configs.[N].id
    integer    Configuration ID
  links.[N].link-config-values.configs.[N].type
    string    Configuration type
  links.[N].link-config-values.extended-configs.name
    string    Name
  links.[N].link-config-values.extended-configs.value
    string    Value
  links.[N].link-config-values.validators.[N]
    array<string>    Validator
  links.[N].creation-user
    string    User who created the link
  links.[N].name
    string    Link name
  links.[N].id
    integer    Link ID
  links.[N].creation-date
    integer    Time when the link was created
  links.[N].connector-name
    string    Connector name. The mappings between the connectors and links are as follows:<ul><li>**generic-jdbc-connector**: link to a relational database</li><li>**obs-connector**: OBS link</li><li>**hdfs-connector**: HDFS link</li><li>**hbase-connector**: HBase or CloudTable link</li><li>**hive-connector**: Hive link</li><li>**ftp-connector/sftp-connector**: link to an FTP or SFTP server</li><li>**mongodb-connector**: MongoDB link</li><li>**redis-connector**: Redis or DCS link</li><li>**kafka-connector**: Kafka link</li><li>**dis-connector**: DIS link</li><li>**elasticsearch-connector**: Elasticsearch or CSS link</li><li>**dli-connector**: DLI link</li><li>**http-connector**: HTTP or HTTPS link. This type of link does not have parameters.</li><li>**dms-kafka-connector**: DMS Kafka link</li></ul>
  links.[N].update-date
    integer    Time when the link was updated
  links.[N].enabled
    boolean    Whether to activate the link. The default value is **true**.
  links.[N].update-user
    string    User who updated the link
  fromTo-unMapping
    string    Source and destination data sources not supported by table/file migration
  batchFromTo-mapping
    string    Source and destination data sources supported by entire DB migration
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "links": [
    {
      "connector-name": "sftp-connector",
      "creation-date": 1516674482640,
      "creation-user": "cdm",
      "enabled": true,
      "link-config-values": {
        "configs": [
          {
            "inputs": [
              {
                "name": "linkConfig.server",
                "type": "STRING",
                "value": "100.94.8.163"
              },
              {
                "name": "linkConfig.port",
                "type": "INTEGER",
                "value": 22
              },
              {
                "name": "linkConfig.username",
                "type": "STRING",
                "value": "root"
              },
              {
                "name": "linkConfig.password",
                "type": "STRING",
                "value": "Add password here"
              }
            ],
            "name": "linkConfig"
          }
        ]
      },
      "name": "sftp_link",
      "update-date": 1516674476022,
      "update-user": "cdm"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
