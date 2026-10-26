# ListBareMetalServersDetail

Users can filter bare metal servers based on the request conditions and obtain detailed information about the bare metal servers.

- Service: BMS (BMS)
- API Version: v1
- Request: `GET /v1.1/{{project_id}}/baremetalservers/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --detail
    optional    string    query    Specifies the level for details about BMS query results. A higher level indicates more details about BMS query results.Available levels include 1, 2, 3, 4. The default level is 4.
  --flavor
    optional    string    query    Specifies the ID of the BMS flavor.
  --limit
    optional    integer    query    Specifies the number of BMSs displayed on each page.The default value is 25 and maximum value is 1000.
  --name
    optional    string    query    BMS name
  --offset
    optional    integer    query    This API is a pagination query API. offset indicates the page number (the start page number is 1). The returned value contains the number of BMSs and details about the BMSs. If offset is specified: BMSs are displayed by pages based on the limit value. By default, the limit value is 1000. The BMSs and total number of BMSs on the offset page are displayed. The maximum number of BMSs is the value of limit. If the number of BMSs is less than the value of limit, the actual number of BMSs is displayed. If offset is not specified: If limit is specified: The BMSs and total number of BMSs are displayed. The maximum number of BMSs is the value of limit. If the number of BMSs is less than the value of limit, the actual number of BMSs is displayed. If limit is not specified: 25 BMSs are displayed on each page. Details about the BMSs on the first page are displayed. If the number of BMSs is less than 25, the actual number of BMSs is displayed.
  --status
    optional    string    query    Specifies the BMS status.Value range: ACTIVE、BUILD、ERROR、HARD_REBOOT、REBOOT、REBUILD、SHUTOFF
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud BMS ListBareMetalServersDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud BMS ListBareMetalServersDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "detail": "value",
    "flavor": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud BMS ListBareMetalServersDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  servers.[N].id
    string    Specifies the BMS ID in UUID format.
  servers.[N].user_id
    string    Specifies the ID of the user to which the BMS belongs. The value is in UUID format.
  servers.[N].name
    string    Specifies the BMS name.
  servers.[N].created
    string    Specifies the time when the BMS was created. The timestamp format is YYYY-MM-DDTHH:MM:SSZ (ISO 8601), for example, 2019-05-22T03:30:52Z.
  servers.[N].updated
    string    Specifies the time when the BMS was updated. The timestamp format is YYYY-MM-DDTHH:MM:SSZ (ISO 8601), for example, 2019-05-22T04:30:52Z.
  servers.[N].tenant_id
    string    Specifies the ID of the tenant owning the BMS. The value is in UUID format. This parameter specifies the same meaning as project_id.
  servers.[N].flavor.id
    string    Specifies the flavor ID of the BMS.
  servers.[N].flavor.name
    string    Specifies the flavor name of the BMS.
  servers.[N].flavor.disk
    integer    Specifies the system disk size in the BMS flavor. The value 0 indicates that the disk size is not limited.
  servers.[N].flavor.vcpus
    integer    Specifies the number of CPU cores in the BMS flavor.
  servers.[N].flavor.ram
    integer    Specifies the memory size (MB) in the BMS flavor.
  servers.[N].flavor.gpus.[N].name
    string    Specifies the name of the GPU device.
  servers.[N].flavor.gpus.[N].count
    integer    Specifies the number of the GPU device.
  servers.[N].flavor.gpus.[N].memory_mb
    integer    Specifies the memory size (MB) of the GPU device.
  servers.[N].flavor.asic_accelerators.[N].name
    string    Specifies the name of the ASIC device.
  servers.[N].flavor.asic_accelerators.[N].count
    integer    Specifies the number of the ASIC device.
  servers.[N].flavor.asic_accelerators.[N].memory_mb
    integer    Specifies the memory size (MB) of the ASIC device.
  servers.[N].status
    string    Specifies the BMS status. Value range:ACTIVE: Running, Stopping, Deleting BUILD: Creating ERROR: Faulty HARD_REBOOT: Forcibly Restarting REBOOT: Restarting DELETED: Deleted SHUTOFF: Stopped, Starting, Deleting, Rebuilding, Reinstalling OS, OS Reinstallation Failed, Frozen
  servers.[N].task_state
    string    Specifies the task status of the BMS. This is an extended attribute. Examples:rebooting: The BMS is being restarted. reboot_started: The BMS is normally restarted. reboot_started_hard: The BMS is forcibly restarted. powering-off: The BMS is being powered off. powering-on: The BMS is being powered on. rebuilding: The BMS is being rebuilt. scheduling: The BMS is being scheduled. deleting: The BMS is being deleted.
  servers.[N].vm_state
    string    Specifies the stable BMS status. This is an extended attribute. Examples:active: The BMS is running.shutoff: The BMS is stopped.reboot: The BMS is restarted.
  servers.[N].availability_zone
    string    Specifies the AZ where the BMS is located.
  servers.[N].fault.message
    string    Specifies the fault information.
  servers.[N].fault.code
    integer    Specifies the fault code.
  servers.[N].fault.details
    string    Specifies the fault details.
  servers.[N].fault.created
    string    Specifies the time when the fault occurred. The time is in ISO 8601 format.
  servers.[N].in_recycle_bin
    boolean    whether the BMS is in the recycle bin.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    {
      "created": "2018-09-06T09:29:27Z",
      "flavor": {
        "asic_accelerators": [],
        "disk": "9309",
        "gpus": [],
        "id": "physical.s1.medium.ondemand",
        "name": "physical.s1.medium.ondemand",
        "ram": "193047",
        "vcpus": "32"
      },
      "id": "b544be62-1b3b-4982-ad98-572b002ac23b",
      "in_recycle_bin": false,
      "name": "bms-test1",
      "spod_id": null,
      "status": "ACTIVE",
      "tenant_id": "bbf1946d374b44a0a2a95533562ba954",
      "updated": "2018-09-10T01:20:58Z",
      "user_id": "0c50494c5816425eb05c40b5e81ab65a",
      "vm_state": "active"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
