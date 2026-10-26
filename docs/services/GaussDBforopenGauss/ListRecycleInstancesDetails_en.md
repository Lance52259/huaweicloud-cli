# ListRecycleInstancesDetails

This API is used to query all DB engine instances in the recycle bin.

- Service: GaussDBforopenGauss (GaussDBforopenGauss)
- API Version: v3
- Request: `GET /v3.1/{{project_id}}/recycle-instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    **Definition**:
    Language.
    **Constraints**:
    N/A
    **Range**:
    - zh-cn
    - en-us
    **Default Value**:
    en-us
  --instance_name
    optional    string    query    **Definition**:
    DB instance name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Number of records returned by a query.
    **Constraints**:
    N/A
    **Range**:
    1–50
    **Default Value**:
    50
  --offset
    optional    integer    query    **Definition**:
    Index offset.
    **Constraints**:
    N/A
    **Range**:
    0–2,147,483,647
    **Default Value**:
    0: The query starts from the first data record.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud GaussDBforopenGauss ListRecycleInstancesDetails --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud GaussDBforopenGauss ListRecycleInstancesDetails --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_name": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud GaussDBforopenGauss ListRecycleInstancesDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    **Definition**:
    Total number of instances.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].id
    string    **Definition**:
    Instance ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].name
    string    **Definition**:
    DR task name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].ha_mode
    string    **Definition**:
    Instance type.
    **Constraints**:
    N/A
    **Range**:
    The value is case-sensitive. The value Enterprise indicates a distributed instance (Enterprise Edition). The value centralization_standard indicates a centralized instance.
    **Default Value**:
    N/A
  instances.[N].engine_name
    string    **Definition**:
    Engine name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].engine_version
    string    **Definition**:
    Engine version.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].pay_model
    string    **Definition**:
    Billing mode (0: pay-per-use; 1: yearly/monthly).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].created_at
    string    **Definition**:
    Creation time, in UTC format. For example, 2018-05-18T06:49:06Z.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].deleted_at
    string    **Definition**:
    Deletion time. The format is yyyy-mm-ddThh:mm:ssZ.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].volume_type
    string    **Definition**:
    Disk type. (SAS: high; SSD: ultrahigh; ESSD: essd).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].volume_size
    string    **Definition**:
    Disk size.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].data_vip
    string    **Definition**:
    Data VIP.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].enterprise_project_id
    string    **Definition**:
    Enterprise project ID.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].enterprise_project_name
    string    **Definition**:
    Enterprise project name.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].backup_level
    string    **Definition**:
    Backup level.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].recycle_backup_id
    string    **Definition**:
    Backup ID (the backup ID generated when the instance is deleted).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].recycle_status
    string    **Definition**:
    Recycle bin backup status. (Running: running; Active: valid).
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  instances.[N].mode
    string    **Definition**:
    Deployment model of the instance for which the patch can be installed.
    **Constraints**:
    N/A
    **Range**:
    distributed: The deployment model can be either independent or combined (basic edition).  centralization_standard: The deployment model can be centralized.
    **Default Value**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "instances": [
    {
      "backup_level": null,
      "created_at": "2022-08-09T09:26:44.000+08:00",
      "data_vip": "25.213.0.41 / 25.213.0.188 / 25.213.0.101 / 25.213.0.82",
      "deleted_at": "2022-08-09T09:26:44.000+08:00",
      "engine_name": "gaussdbv5",
      "engine_version": "V2.0-2.3.0",
      "enterprise_project_id": 0,
      "enterprise_project_name": null,
      "ha_mode": "Ha",
      "id": "21f20e55999947a9938ad0453b757e72in14",
      "mode": "enterprise",
      "name": "gaussdbv5_CCv20_bms_default_1_20220827012852",
      "pay_model": 0,
      "recycle_backup_id": "00b755ed678e41d18c74b28e2ad41bdcbr14",
      "recycle_status": "Active",
      "volume_size": "",
      "volume_type": "localssd"
    },
    {
      "backup_level": null,
      "created_at": "2022-08-09T09:26:44.000+08:00",
      "data_vip": "173.202.10.246 / 173.202.10.205 / 173.202.10.175",
      "deleted_at": "2022-08-09T09:26:44.000+08:00",
      "engine_name": "gaussdbv5",
      "engine_version": "V2.0-2.3.0",
      "enterprise_project_id": 0,
      "enterprise_project_name": null,
      "ha_mode": "Ha",
      "id": "a9df5b52b32e4571b1b6425a78a32956in14",
      "mode": "enterprise",
      "name": "ecs-lxy-backup-3",
      "pay_model": 0,
      "recycle_backup_id": "ef393704ef0045d1b6226b6f2cdc48a7br14",
      "recycle_status": "Active",
      "volume_size": "",
      "volume_type": "ultrahigh"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
