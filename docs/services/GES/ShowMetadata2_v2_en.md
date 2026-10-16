# ShowMetadata2

This API is used to query the metadata of a graph.

- Service: GES (GES)
- API Version: v2
- Request: `GET /v2/{{project_id}}/graphs/metadatas/{{metadata_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --metadata_id
    required    string    path    Metadata ID
```

## Examples

```bash
hcloud GES ShowMetadata2/v2 --cli-profile=profileName --project_id=value --metadata_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  encrypted
    boolean    Whether metadata is encrypted
  master_key_name
    string    KMS Key Name
  master_key_id
    string    Key ID
  ges_metadata.labels.[N].name
    string    Label name
  ges_metadata.labels.[N].properties.[N].{*}
    string    label
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "encrypted": false,
  "ges_metadata": {
    "labels": [
      {
        "name": "friends"
      },
      {
        "name": "movie",
        "properties": [
          {
            "cardinality": "single",
            "data_type": "string",
            "name": "ChineseTitle"
          },
          {
            "cardinality": "single",
            "data_type": "int",
            "name": "Year"
          },
          {
            "cardinality": "set",
            "data_type": "string",
            "name": "Genres"
          }
        ]
      },
      {
        "name": "user",
        "properties": [
          {
            "cardinality": "single",
            "data_type": "string",
            "name": "ChineseName"
          },
          {
            "cardinality": "single",
            "data_type": "enum",
            "name": "Gender",
            "type_name1": "F",
            "type_name2": "M",
            "type_name_count": "2"
          },
          {
            "cardinality": "single",
            "data_type": "enum",
            "name": "Age",
            "type_name1": "Under 18",
            "type_name2": "18-24",
            "type_name3": "25-34",
            "type_name4": "35-44",
            "type_name5": "45-49",
            "type_name6": "50-55",
            "type_name7": "56+",
            "type_name_count": "7"
          },
          {
            "cardinality": "single",
            "data_type": "string",
            "name": "Occupation"
          },
          {
            "cardinality": "single",
            "data_type": "char array",
            "max_data_size": "12",
            "name": "Zip-code"
          }
        ]
      },
      {
        "name": "rate",
        "properties": [
          {
            "cardinality": "single",
            "data_type": "int",
            "name": "Score"
          },
          {
            "cardinality": "single",
            "data_type": "date",
            "name": "Datetime"
          }
        ]
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "GES.2067",
  "error_msg": "6b74069d-3cf3-4cc0-9118-2478e23b87a does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
