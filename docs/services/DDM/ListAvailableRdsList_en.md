# ListAvailableRdsList

This API is used to query DB instances that can be used for creating a schema.

- Service: DDM (DDM)
- API Version: v1
- Request: `GET /v1/{{project_id}}/instances/{{instance_id}}/rds`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    DDM instance ID.
  --limit
    optional    integer    query    Number of records displayed on each page. The value is greater than 0 and not greater than 1000. The default value is 128.
  --offset
    optional    integer    query    Which page the server starts returning items. The start value cannot be less than 0. The default value is 0.
```

## Examples

```bash
hcloud DDM ListAvailableRdsList --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  instances.[N].azCode
    string    AZ
  instances.[N].engineName
    string    Engine name of the DB instance.
  instances.[N].engineSoftwareVersion
    string    Engine version of the DB instance.
  instances.[N].id
    string    DB instance ID.
  instances.[N].mode
    string    DB instance type (primary/standby or single-node).
  instances.[N].name
    string    DB instance name.
  instances.[N].port
    integer    Port for connecting to the DB instance.
  instances.[N].privateIp
    string    Private IP address for connecting to the DB instance.
  instances.[N].projectId
    string    Project ID of the tenant whom the DB instance belongs to in a region.
  instances.[N].status
    string    DB instance status.
  instances.[N].timeZone
    string    Time zone.
  limit
    integer    Number of records displayed on each page.
  offset
    integer    Which page the server starts returning items.
  total
    integer    Total collections.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "azCode": "az1xahzaz1xahz",
      "engineName": "mysql",
      "engineSoftwareVersion": 5.7,
      "id": "c6f68fed9e74478c8679479a07d7d568in01",
      "mode": "Ha",
      "name": "test-ddm-no-delete-test01-00",
      "port": 3306,
      "privateIp": "192.168.23.97",
      "projectId": "055d9f4ee780d4d42f96c01c1bc3c50c",
      "status": "normal",
      "timeZone": "UTC+08: 00"
    },
    {
      "azCode": "az1xahzaz1xahz",
      "engineName": "mysql",
      "engineSoftwareVersion": 5.7,
      "id": "337e2598c2a64cb5935079f85996731din01",
      "mode": "Ha",
      "name": "test-ddm-no-delete-test01",
      "port": 3306,
      "privateIp": "192.168.23.221",
      "projectId": "055d9f4ee780d4d42f96c01c1bc3c50c",
      "status": "normal",
      "timeZone": "UTC+08: 00"
    }
  ],
  "limit": 6,
  "offset": 0,
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### Error response example (HTTP 500)

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
