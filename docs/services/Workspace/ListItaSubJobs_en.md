# ListItaSubJobs

Queries the execution status of an asynchronous task, such as a desktop creation task.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/workspace-sub-jobs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --desktop_pool_id
    optional    string    query    Desktop pool ID.
  --job_id
    optional    string    query    Job ID. You are advised to set either **job_type** or **job_id**, or both.
  --job_type
    optional    string    query    Task type. You are advised to set either **job_type** or **job_id**, or both.
    - **createDesktops**: creating a desktop
    - **applyWorkspace**: enabling Huawei Cloud Workspace
    - **cancelWorkspace**: canceling Huawei Cloud Workspace
    - **expandVolumes**: expanding disk capacity
    - **addVolumes**: adding a disk
    - **rebuildDesktopss**: rebuilding a desktop system disk
    - **createSnapshot**: creating a disk snapshot
    - **deleteSnapshot**: deleting a disk snapshot
    - **deleteDesktops**: deleting a desktop
    - **desktopRejoinDomain**: re-adding a desktop to a domain
    - **operateDesktops**: performing operations on a desktop
    - **restoreDesktopBySnapshot**: restoring a desktop using a snapshot
    - **desktopToImage**: converting a desktop to an image
    - **attachDesktops**: assigning a desktop
    - **deleteVolumes**: deleting a desktop disk (data disk)
    - **createWksSnapshot**: creating a snapshot
    - **deleteWksSnapshot**: deleting a snapshot
    - **createDesktopPool**: creating a desktop pool
    - **expandDesktopPool**: expanding the desktop pool capacity
    - **deleteDesktopPoolVolumes**: deleting a desktop disk (data disk) from a desktop pool
    - **rebuildDesktopPool**: rebuilding system disks of a desktop pool
    - **addDesktopPoolVolumes**: adding a disk to a desktop pool
    - **detachDesktops**: unbinding a desktop from a desktop pool
    - **attachDesktopPool**: assigning desktops in a desktop pool
    - **batchDetachDesktops**: unbinding desktops from users in batches
    - **executeDesktopsAction**: performing operations on a desktop
    - **changeDesktopNetwork**: switching the network of a desktop
    - **batchChangeDesktopNetwork**: switching the network of desktops in batches
  --limit
    optional    integer    query    Pagination query. The value ranges from 0 to 1000 and defaults to **1000**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --status
    optional    string    query    Task status.
    - **SUCCESS**: succeeded
    - **RUNNING**: running
    - **FAILED**: failed
    - **WAITING**: waiting for execution
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListItaSubJobs --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListItaSubJobs --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_pool_id": "value",
    "job_id": "value",
    "job_type": "value",
    "limit": 1,
    "offset": 1,
    "status": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListItaSubJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of tasks in the task list.
  jobs.[N].id
    string    Subtask ID.
  jobs.[N].job_type
    string    Task type.
  jobs.[N].entities.desktop_id
    string    Desktop ID.
  jobs.[N].entities.product_id
    string    Package ID.
  jobs.[N].entities.user_name
    string    Username.
  jobs.[N].entities.desktop_name
    string    Desktop name.
  jobs.[N].entities.ip_address
    string    IP address.
  jobs.[N].begin_time
    string    Task creation time.
  jobs.[N].end_time
    string    Task end time.
  jobs.[N].status
    string    Task status.
  jobs.[N].error_code
    string    Error code of a failed task.
  jobs.[N].fail_reason
    string    Task failure cause.
  jobs.[N].host
    string    IP address of the server where the task is executed.
  jobs.[N].project_id
    string    Project ID.
  jobs.[N].job_id
    string    Task ID.
  jobs.[N].process
    integer    Task progress.
  jobs.[N].attach_user
    string    Associate user.
  jobs.[N].entity
    string    Operation object.
  jobs.[N].ip_address
    string    IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "jobs": [
    {
      "begin_time": "2020-04-10 06:45:14",
      "end_time": "2020-04-10 07:06:10",
      "entities": {
        "desktop_id": "9d30c8ac-77b5-4453-80da-8f027223ee99",
        "product_id": "workspace.c2.large.windows",
        "user_name": "user-test-01"
      },
      "id": "e43caef5-e478-4624-9e8c-b0b636331cbc",
      "job_id": "0e2dae94-23ff-449a-bb9c-1b808cf2106d",
      "job_type": "createDesktops",
      "status": "RUNNING"
    },
    {
      "begin_time": "2020-04-10 06:45:14",
      "end_time": "2020-04-10 07:05:49",
      "entities": {
        "desktop_id": "14cccba0-12a6-4b66-9fd9-57290328f8da",
        "product_id": "workspace.c2.large.windows",
        "user_name": "user-test-01"
      },
      "id": "cf5043e9-dd94-43be-9c07-6dba5d43c4d2",
      "job_id": "0e2dae94-23ff-449a-bb9c-1b808cf2106d",
      "job_type": "createDesktops",
      "status": "RUNNING"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
