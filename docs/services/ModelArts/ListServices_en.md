# ListServices

This API is used to obtain model services.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --infer_type
    optional    string    query    Inference mode. By default, the inference mode is not filtered. Options:
    - **real-time**
    - **batch**
    - [**edge**](tag:hc,hk)
  --limit
    optional    integer    query    Maximum number of records returned on each page. Default value: **1000**
  --model_id
    optional    string    query    Model ID, which can be obtained from the response body when an AI application is created. You can also obtain the AI applications owned by the current user by calling the API for querying the AI application list. The model_id field indicates the model ID. By default, model IDs are not filtered.
  --offset
    optional    integer    query    Start page for pagination display. The default value is **0**.
  --order
    optional    string    query    Sorting order. Enums:
    - **asc**: ascending order
    - **desc**: descending order (default value)
  --service_id
    optional    string    query    Service ID. You can obtain the service ID from the response body when creating a service or obtain the services owned by the current user by calling the API for querying the service list. The service_id field indicates the service ID. By default, service IDs are not filtered.
  --service_name
    optional    string    query    Service name, which is specified by the user during creation. By default, the service name is not filtered.
  --sort_by
    optional    string    query    Sorting field. Enums:
    - **publish_at**: service publishing time, which is the default value
    - **service_name**: service name
    - **transition_at**: update time
  --status
    optional    string    query    Service status. By default, the service status is not filtered. Options:
    - **running**: The service is running properly.
    - **deploying**: The service is being deployed, including image creation and resource scheduling deployment.
    - **concerning**: An alarm has been generated, indicating that some backend instances malfunction.
    - **failed**: Deploying the service failed. For details about the failure cause, see the event and log tab pages.
    - **stopped**: The service has been stopped.
    - **finished**: Service running is completed. This status is available only for batch services.
    - stopping: The VM is being stopped.
    - deleting: The VM is being deleted.
    - pending: to be started. This state is available only when the system is online.
    - waiting: The resource is queuing. This state is available only for online services.
  --tags
    optional    string    query    Tag. By default, tags are not filtered.
  --workspace_id
    optional    string    query    Workspace ID [For details about how to obtain the value, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc) If no workspace is created, the default value is 0. If a workspace is created and used, the actual value prevails.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListServices --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListServices --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "infer_type": "value",
    "limit": 1,
    "model_id": "value",
    "offset": 1,
    "order": "value",
    "service_id": "value",
    "service_name": "value",
    "sort_by": "value",
    "status": "value",
    "tags": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListServices --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of services that meet the search criteria when no paging is performed
  count
    integer    Number of services in the query result. If **offset** and **limit** are not configured, the values of **count** and **total** are the same.
  services.[N].failed_times
    integer    Number of failed service calls
  services.[N].owner
    string    User to which a service belongs
  services.[N].due_time
    number    Time when an online service automatically stops, in milliseconds calculated from 1970.1.1 0:0:0 UTC. This parameter is not returned if automatic stop is not configured.
  services.[N].finished_time
    number    Batch service completion time, in milliseconds calculated from 1970.1.1 0:0:0 UTC. This parameter is returned only when the service is a batch service.
  services.[N].infer_type
    string    Inference mode. Options:
    - **real-time**
    - **batch**
    - [**edge**](tag:hc,hk)
  services.[N].service_name
    string    Service name
  services.[N].description
    string    Service description
  services.[N].project
    string    Project to which a service belongs
  services.[N].invocation_times
    integer    Total number of service calls
  services.[N].publish_at
    integer    Latest service release time, in milliseconds calculated from 1970.1.1 0:0:0 UTC.
  services.[N].workspace_id
    string    Workspace ID
  services.[N].schedule.[N].duration
    integer    Value mapping a time unit. For example, if the task stops after two hours, set **time_unit** to **HOURS** and **duration** to **2**.
  services.[N].schedule.[N].time_unit
    string    Scheduling time unit. Possible values are **DAYS**, **HOURS**, and **MINUTES**.
  services.[N].schedule.[N].type
    string    Scheduling type. Currently, the value can only be stop, indicating that the task automatically stops after a specified period of time.
  services.[N].start_time
    number    Batch service start time, in milliseconds calculated from 1970.1.1 0:0:0 UTC. This parameter is returned only when the service is a batch service.
  services.[N].operation_time
    number    Operation time of a request
  services.[N].is_shared
    boolean    Whether a service is subscribed True indicates that the service is a subscription service.
  services.[N].service_id
    string    Service ID
  services.[N].progress
    integer    Deployment progress. This parameter is available when the status is **deploying**.
  services.[N].shared_count
    number    Number of subscribed services
  services.[N].tenant
    string    Tenant to which a service belongs
  services.[N].status
    string    Service status. Options: 
    - **running**: The service is running properly. 
    - **deploying**: The service is being deployed, including image creation and resource scheduling deployment. 
    - **concerning**: An alarm has been generated, indicating that some backend instances malfunction. 
    - **failed**: Deploying the service failed. For details about the failure cause, see the event and log tab pages. 
    - **stopped**: The service has been stopped. 
    - **finished**: Service running is completed. This status is available only for batch services.
  services.[N].is_opened_sample_collection
    string    Whether to enable data collection, which defaults to **false**
  services.[N].transition_at
    number    Time when the service status changes
  services.[N].is_free
    boolean    Whether a free-of-charge flavor is used
  services.[N].additional_properties.{*}
    string    Additional service attribute. If this parameter is not configured, no value will be returned.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "services": [
    {
      "description": "",
      "failed_times": 1,
      "infer_type": "real-time",
      "invocation_times": 50,
      "is_shared": false,
      "owner": "b575785bcece44beb23597770fb819f9",
      "project": "b575785bcece44beb23597770fb819f9",
      "publish_at": 1243143243,
      "service_id": "195c1f2d-136d-40af-a0f3-db5717d2634a",
      "service_name": "mnist",
      "shared_count": 0,
      "status": "running",
      "tenant": "b575785bcece44beb23597770fb819f9",
      "workspace_id": 0
    }
  ],
  "total_count": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
