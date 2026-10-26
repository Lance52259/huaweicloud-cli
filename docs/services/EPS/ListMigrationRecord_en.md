# ListMigrationRecord

Querying Resource Migration Records

- Service: EPS (EPS)
- API Version: v1
- Request: `GET /v1.0/enterprise-projects/migrate-record/list`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --end_time
    optional    string    query    Ended
  --limit
    optional    integer    query    Number of records returned by a query.
  --offset
    optional    string    query    Index position. The query starts from the next data record specified by offset.
  --resource_id
    optional    string    query    Resource ID.
  --start_time
    optional    string    query    Started
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EPS ListMigrationRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EPS ListMigrationRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "end_time": "value",
    "limit": 1,
    "offset": "value",
    "resource_id": "value",
    "start_time": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EPS ListMigrationRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  records.[N].associated
    boolean    Associated Migration
  records.[N].code
    string    Response code
  records.[N].message
    string    Response Parameters
  records.[N].project_id
    string    Project ID
  records.[N].project_name
    string    Project name
  records.[N].region_id
    string    Region ID
  records.[N].event_time
    string    Time when an event occurs
  records.[N].user_name
    string    User Name
  records.[N].operate_type
    string    Migration Object
  records.[N].resource_id
    string    Resource ID
  records.[N].resource_name
    string    Resource name
  records.[N].resource_type
    string    Resource Type
  records.[N].initiate_ep_id
    string    ID of the enterprise project that initiates the request.
  records.[N].initiate_ep_name
    string    Name of the project that initiates the business.
  records.[N].origin_ep_id
    string    Source enterprise project ID.
  records.[N].origin_ep_name
    string    Source Enterprise Project Name.
  records.[N].target_ep_id
    string    ID of the target enterprise project.
  records.[N].target_ep_name
    string    Target Enterprise Project Name.
  records.[N].exist_failed
    string    Whether there is a failure.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "records": [
    {
      "associated": "false",
      "code": "0",
      "event_time": 1753267100170,
      "exist_failed\"": false,
      "initiate_ep_id\"": "0",
      "initiate_ep_name": "default",
      "message": "success",
      "operate_type": "migrateOut",
      "origin_ep_id": "0",
      "origin_ep_name": "default",
      "project_id": "05c734153980d4202f2ec0176f1ef6b9",
      "project_name": "cn-north-7",
      "region_id": "cn-north-7",
      "resource_id": "295f88ce-7036-4eb0-b51e-9a8111933acd",
      "resource_name": "cceccc-cce-node-tcumn",
      "resource_type": "security-groups",
      "target_ep_id": "fb26433d-734b-4909-bcdb-45157785fb26",
      "target_ep_name": "dwq",
      "user_name": "xxx"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
