# CreateEvents

This API is used to report custom events. Events with the same **time**, **project_id**, **event_source**, **event_name**, **event_type**, **sub_event_type**, **event_state**, **event_level**, **event_user**, **resource_id**, and **resource_name** fields are considered as the same event.

- Service: CES (CES)
- API Version: v1
- Request: `POST /V1.0/{{project_id}}/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N].detail.content
    optional    string    body    **Definition**:
    Event content.
    **Constraints**:
    N/A
    **Range**:
    [0,4096]
    **Default Value**:
    N/A
  --[N].detail.dimensions.[N].name
    optional    string    body    **Definition**
    Dimension of a resource. For example, the dimension of an ECS is **instance_id**. A maximum of four dimensions are supported. For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value starts with a letter and allows 1 to 32 characters. It can contain only letters, digits, underscores (_), and hyphens (-).
    **Default Value**
    N/A
  --[N].detail.dimensions.[N].value
    optional    string    body    **Definition**
    Resource dimension value, which is an instance ID, for example, **4270ff17-aba3-4138-89fa-820594c39755**.
    **Constraints**
    N/A
    **Range**
    1 to 256 characters
    **Default Value**
    N/A
  --[N].detail.event_level
    optional    string    body    **Definition**:
    Event severity.
    **Constraints**:
    N/A
    **Range**:
    The value can be:
    - **Critical**
    - **Major**
    - **Minor**
    - **Info**
    **Default Value**:
    N/A
  --[N].detail.event_state
    optional    string    body    **Definition**:
    Event status.
    **Constraints**:
    N/A
    **Range**:
    The value can be:
    - **normal**: expected event
    - **warning**: abnormal event
    - **incident**: critical event
    **Default Value**:
    N/A
  --[N].detail.event_type
    optional    string    body    **Definition**:
    Event type.
    **Constraints**:
    **EVENT.SYS** indicates a system event, which cannot be reported by users. Only **EVENT.CUSTOM** can be transferred.
    **Range**:
    The value can be:
    - **EVENT.SYS**: system events
    - **EVENT.CUSTOM**: custom events
    **Default Value**:
    N/A
  --[N].detail.event_user
    optional    string    body    **Definition**:
    Event user.
    **Constraints**:
    N/A
    **Range**:
    The value allows 0 to 64 characters and can contain letters, digits, underscores (_), hyphens (-), and spaces.
    **Default Value**:
    N/A
  --[N].detail.group_id
    optional    string    body    **Definition**:
    ID of the resource group that the event belongs to.
    This ID must be valid.
    To query the group ID, you can:
    1. Log in to the management console.
    2. Choose **Cloud Eye**.
    3. Choose **Resource Groups** in the navigation pane.
    Obtain the group ID in the **Name/ID** column.
    **Constraints**:
    N/A
    **Range**:
    24 characters
    **Default Value**:
    N/A
  --[N].detail.resource_id
    optional    string    body    **Definition**
    Resource ID.
    To query the resource ID, you can:
    1. Log in to the management console.
    2. Choose **Compute** > **Elastic Cloud Server**.
    On the **Resource Overview** page, obtain the resource ID.
    **Constraints**
    N/A
    **Range**
    The value allows a maximum of 128 characters and can only contain letters, digits, underscores (_), hyphens (-), and colons (:). Example: **6a69bf28-ee62-49f3-9785-845dacd799ec**
    **Default Value**
    N/A
  --[N].detail.resource_name
    optional    string    body    **Definition**
    Resource name.
    **Constraints**
    N/A
    **Range**
    The value allows a maximum of 128 characters and can contain letters, digits, at signs (@), underscores (_), hyphens (-), and periods (.).
    **Default Value**
    N/A
  --[N].detail.sub_event_type
    optional    string    body    **Definition**:
    Event subcategory.
    **Constraints**:
    N/A
    **Range**:
    The value can be:
    - **SUB_EVENT.OPS**: O&M event
    - **SUB_EVENT.PLAN**: planned event
    - **SUB_EVENT.CUSTOM**: custom event
    **Default Value**:
    N/A
  --[N].event_name
    optional    string    body    **Definition**:
    Event name.
    **Constraints**:
    N/A
    **Range**:
    The value must start with a letter and can include 1 to 64 characters. It can only contain letters, digits, and underscores (_).
    **Default Value**:
    N/A
  --[N].event_source
    optional    string    body    **Definition**:
    Event source.
    **Constraints**:
    N/A
    **Range**:
    The value is in the service.item format. You can set this parameter based on your service needs.
    It can include 3 to 32 characters. **service** and **item** each must start with a letter and contain only letters, digits, and underscores (_).
    **Default Value**:
    N/A
  --[N].time
    optional    integer    body    **Definition**:
    Time when an event occurred. The value is a UNIX timestamp in milliseconds.
    **Constraints**:
    Since there is a latency between the client and the server, the timestamp when data was inserted must be within the time range [Current time – 1h + 10s, Current time + 10 mins – 10s]. In this way, the data will be inserted to the database without being affected by the latency.
    **Range**:
    The timestamp when data was inserted must be within the time range [Current time – 1h + 10s, Current time + 10 mins – 10s].
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES CreateEvents/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES CreateEvents/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "detail": {
      "content": "string",
      "dimensions": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "event_level": "Critical",
      "event_state": "normal",
      "event_type": "EVENT.SYS",
      "event_user": "string",
      "group_id": "string",
      "resource_id": "string",
      "resource_name": "string",
      "sub_event_type": "SUB_EVENT.OPS"
    },
    "event_name": "string",
    "event_source": "string",
    "time": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES CreateEvents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  [N].event_id
    string    **Definition**
    Event ID.
    **Range**
    N/A
  [N].event_name
    string    **Definition**
    Event name.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 201)

```json
[
  {
    "event_id": "evdgiqwgedkkcvhdjcdu346",
    "event_name": "systemInvaded"
  },
  {
    "event_id": "evdgiqwgedkkcvhdjcdu347",
    "event_name": "systemParalysis"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
