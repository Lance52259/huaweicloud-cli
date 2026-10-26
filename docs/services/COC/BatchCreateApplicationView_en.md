# BatchCreateApplicationView

Batch create applications, groups, and components

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/application-view/batch-create`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --application_list.[N].description
    optional    string    body    application Description
  --application_list.[N].level
    optional    string    body    Hierarchy: The default application level is 1, and the sub-application level is 2
  --application_list.[N].name
    optional    string    body    application Name
  --application_list.[N].parent_name
    optional    string    body    Parent Node Name
  --component_list.[N].name
    optional    string    body    Component Name
  --component_list.[N].parent_name
    optional    string    body    Parent Node Name
  --group_list.[N].application_name
    optional    string    body    application name for group association
  --group_list.[N].cmdb_resource_id_list.[N]
    optional    array<string>    body    List of associated resource IDs
  --group_list.[N].component_name
    optional    string    body    Indicates the name of the component associated with the group
  --group_list.[N].name
    optional    string    body    Group Name
  --group_list.[N].parent_name
    optional    string    body    Parent Node Name
  --group_list.[N].region_id
    optional    string    body    region id
  --group_list.[N].related_domain_id
    optional    string    body    Specifies the ID of the associated tenant
  --group_list.[N].relation_configurations.[N].parameters.{*}
    optional    string    body    Configuration Parameters
  --group_list.[N].relation_configurations.[N].type
    optional    string    body    Configuration type, the application-component-environment corresponding to this configuration group in the APM service, which can be used to obtain performance information related to the APM service during fault diagnosis
  --group_list.[N].sync_mode
    optional    string    body    Synchronous Mode
  --group_list.[N].sync_rules.[N].ep_id
    optional    string    body    Enterprise project ID
  --group_list.[N].sync_rules.[N].rule_tags
    optional    string    body    Related Tags
  --group_list.[N].vendor
    optional    string    body    yunguang Commercial Information
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC BatchCreateApplicationView --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC BatchCreateApplicationView --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "application_list": [
      {
        "description": "value",
        "level": "value",
        "name": "value",
        "parent_name": "value"
      }
    ],
    "component_list": [
      {
        "name": "value",
        "parent_name": "value"
      }
    ],
    "group_list": [
      {
        "application_name": "value",
        "cmdb_resource_id_list": [
          {}
        ],
        "component_name": "value",
        "name": "value",
        "parent_name": "value",
        "region_id": "value",
        "related_domain_id": "value",
        "relation_configurations": [
          {
            "parameters": {
              "{*}": "value"
            },
            "type": "value"
          }
        ],
        "sync_mode": "value",
        "sync_rules": [
          {
            "ep_id": "value",
            "rule_tags": "value"
          }
        ],
        "vendor": "value"
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC BatchCreateApplicationView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.application_ids.[N]
    array<string>    list of application id.
  data.component_ids.[N]
    array<string>    list of component id.
  data.group_ids.[N]
    array<string>    list of group id.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": {
    "application_ids": [
      "68906f0d2e9e061ab9424d0d",
      "68906f0d2e9e061ab9424d0c"
    ],
    "component_ids": [
      "68906f0d2e9e061ab9424d0e"
    ],
    "group_ids": [
      "68906f0d2e9e061ab9424d10"
    ]
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
