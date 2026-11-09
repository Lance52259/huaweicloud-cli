# CreateApplicationGroup

Create Group.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/groups`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --component_id
    required    string    body    Component ID.
  --name
    required    string    body    Group name.
  --region_id
    required    string    body    region id。
  --sync_mode
    required    string    body    Resource synchronization mode. MANUAL indicates manual synchronization, and AUTO indicates intelligent association.
  --application_id
    optional    string    body    Application ID.
  --related_domain_id
    optional    string    body    Associated account ID.
  --relation_configurations.[N].parameters.{*}
    optional    string    body    Configuration Parameters
  --relation_configurations.[N].type
    optional    string    body    Configuration type, the application-component-environment corresponding to this configuration group in the APM service, which can be used to obtain performance information related to the APM service during fault diagnosis
  --sync_rules.[N].ep_id
    optional    string    body    Enterprise project ID.
  --sync_rules.[N].rule_tags
    optional    string    body    Associated tags.
  --vendor
    optional    string    body    Manufacturer (default RMS, can be filled as RMS/ALI/OTHER).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC CreateApplicationGroup --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC CreateApplicationGroup --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "application_id": "string",
    "component_id": "id",
    "name": "name",
    "region_id": "region",
    "related_domain_id": "domainId",
    "relation_configurations": [
      {
        "parameters": {
          "{*}": "value"
        },
        "type": "string"
      }
    ],
    "sync_mode": "string",
    "sync_rules": [
      {
        "ep_id": "string",
        "rule_tags": "string"
      }
    ],
    "vendor": "RMS"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC CreateApplicationGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.id
    string    UUID assigned by CloudCMDB.
  data.name
    string    Name.
  data.vendor
    string    Manufacturer (default RMS, can be filled as RMS/ALI/OTHER).
  data.code
    string    Group code.
  data.domain_id
    string    Domain ID.
  data.region_id
    string    region id。
  data.component_id
    string    Component ID.
  data.application_id
    string    Application ID.
  data.path
    string    Group path.
  data.sync_mode
    string    Resource association mode. MANUAL indicates manual association, and AUTO indicates intelligent association.
  data.create_time
    string    Create time.
  data.update_time
    string    Update time.
  data.sync_rules.[N].ep_id
    string    Enterprise project ID.
  data.sync_rules.[N].rule_tags
    string    Associated tags.
  data.related_domain_id
    string    Domain ID to which the cross-account resource belongs.
  data.relation_configurations.[N].type
    string    Configuration type, the application-component-environment corresponding to this configuration group in the APM service, which can be used to obtain performance information related to the APM service during fault diagnosis
  data.relation_configurations.[N].parameters.{*}
    string    Configuration Parameters
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "application_id": "string",
      "code": "string",
      "component_id": "string",
      "create_time": "string",
      "domain_id": "string",
      "id": "string",
      "name": "68510b8a61c21e48e03d26fb",
      "path": "string",
      "region_id": "string",
      "related_domain_id": null,
      "relation_configurations": null,
      "sync_mode": "string",
      "sync_rules": "string",
      "update_time": "string",
      "vendor": "RMS"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
