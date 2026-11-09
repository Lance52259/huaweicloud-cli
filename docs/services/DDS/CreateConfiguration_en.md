# CreateConfiguration

Creating a Parameter Template

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    **Definition**
    Parameter template name.
    **Constraints**
    The template name can contain 1 to 64 characters. Only letters (case-sensitive), digits, hyphens (-), underscores (_), and periods (.) are allowed.
    **Range**
    N/A
    **Default Value**
    N/A
  --datastore.node_type
    optional    string    body    **Definition**
    Node type of parameter template node_type.
    **Constraints**
    N/A
    **Range**
    - mongos: the mongos node type.
    - shard: the shard node type.
    - config: the config node type.
    - replica: the replica set type.
    - readonly: the read replica type of a replica set instance.
    - shard_readonly: the read replica type of a cluster instance.
    - single: the single node type.
    **Default Value**
    N/A
  --datastore.version
    optional    string    body    **Definition**
    Database version.
    **Constraints**
    N/A
    **Range**
    The value can be 5.0, 4.4, 4.2, 4.0, or 3.4.
    **Default Value**
    N/A
  --description
    optional    string    body    **Definition**
    Parameter template description.
    **Constraints**
    The description can consist of up to 256 characters. It cannot contain carriage returns or any of the following special characters: >!<"&'=
    **Range**
    N/A
    **Default Value**
    The value is left blank by default.
  --entity_id
    optional    string    body    **Definition**
    Instance ID, group ID, or node ID. You can call the API used for querying instances and details to obtain the value. If you do not have an instance, you can call the API used for creating a DB instance.
    If this parameter is specified, the parameter template is created based on the parameter information of the instance, group, or node. The parameter_values and datastore parameters are ignored.
    **Constraints**
    N/A
    **Range**
    If the instance type is cluster, the value is the ID of the shard or config group, ID of the mongos node, or ID of the read replica.
    If the instance type is replica set, the value is the instance ID or ID of the read replica.
    If the instance type is single node, the value is the instance ID.
    **Default Value**
    N/A
  --parameter_values.{*}
    optional    string    body    **Definition**
    Mapping between parameter names and parameter values. You can customize parameter values based on the parameters in the default parameter template.
    **Constraints**
    This parameter is mandatory when entity_id is not transferred.
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS CreateConfiguration --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS CreateConfiguration --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "datastore": {
      "node_type": "string",
      "version": "string"
    },
    "description": "string",
    "entity_id": "string",
    "name": "string",
    "parameter_values": {
      "{*}": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS CreateConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  configuration.id
    string    Parameter template ID.
  configuration.name
    string    Parameter template name.
  configuration.description
    string    Parameter template description.
  configuration.datastore_version
    string    Database version.
  configuration.datastore_name
    string    Database type.
  configuration.created
    string    'Creation time in the "yyyy-MM-ddTHH:mm:ssZ" format.
     T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.'
  configuration.updated
    string    'Update time in the "yyyy-MM-ddTHH:mm:ssZ" format.
     T is the separator between the calendar and the hourly notation of time. Z indicates the time zone offset.'
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "configuration": {
    "created": "2018-09-19T02:54:21",
    "datastore_name": "mongodb",
    "datastore_version": "3.4",
    "description": "parameter1",
    "id": "7b4e07852bd54016906e89461b3182cdpr02",
    "name": "myparameter",
    "updated": "2018-09-19T02:54:21"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
