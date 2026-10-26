# ListEventDetail

This API is used to query details of an event based on the event name.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/event/{{event_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_name
    required    string    path    **Definition**:
    Event name. The name can be a system event name or a custom event name.
    **Constraints**:
    N/A
    **Range**:
    1 to 64 characters
    **Default Value**:
    N/A
  --event_type
    required    string    query    **Definition**:
    Event type.
    **Constraints**:
    N/A
    **Range**:
    The value can be:
    - **EVENT.SYS**: system events
    - **EVENT.CUSTOM**: custom events
    **Default Value**:
    N/A
  --event_level
    optional    string    query    **Definition**:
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
  --event_source
    optional    string    query    **Definition**
    Event source. The value is the namespace of each cloud service. For details, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    0 to 32 characters.
    A regular expression matches a string that consists of letters, digits, and underscores (_), with a letter at the beginning and a dot (.) in the middle.
    **Default Value**
    N/A
  --event_state
    optional    string    query    **Definition**:
    Event status
    **Constraints**:
    N/A
    **Range**:
    The value can be:
    - **normal**
    - **warning**
    - **incident**
    **Default Value**:
    N/A
  --event_user
    optional    string    query    **Definition**:
    Name of the user who reports the event monitoring data. It can also be a project ID.
    **Constraints**:
    N/A
    **Range**:
    The value can contain 0 to 64 characters.
    A regular expression that matches strings made up of letters (optional), digits, underscores (_), hyphens (-), slashes (/), spaces, at symbols (@), or dots (.).
    **Default Value**:
    N/A
  --from
    optional    integer    query    **Definition**:
    Start time of the query. The value is a UNIX timestamp, in milliseconds. Example: **1605952700911**
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    N/A
  --limit
    optional    integer    query    **Definition**:
    Maximum number of records that can be queried at a time.
    **Constraints**:
    N/A
    **Range**:
    The value is an integer ranging from **1** to **100**.
    **Default Value**:
    100
  --start
    optional    integer    query    **Definition**:
    Pagination start value.
    **Constraints**:
    N/A
    **Range**:
    N/A
    **Default Value**:
    0
  --sub_event_type
    optional    string    query    **Definition**:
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
  --to
    optional    integer    query    **Definition**:
    End time of the query. The value is a UNIX timestamp in milliseconds.
    **Constraints**:
    The time of **from** must be earlier than that of **to**.
    **Range**:
    N/A
    **Default Value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListEventDetail/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListEventDetail/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "event_name": "value",
    "project_id": "value"
  },
  "query": {
    "event_level": "value",
    "event_source": "value",
    "event_state": "value",
    "event_type": "value",
    "event_user": "value",
    "from": 1,
    "limit": 1,
    "start": 1,
    "sub_event_type": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListEventDetail/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  event_name
    string    **Definition**:
    Event name, which can be the name of a system event or a custom event.
    **Range**:
    N/A
  event_type
    string    **Definition**:
    Event type.
    **Range**:
    The value can be:
    - **EVENT.SYS**: system events
    - **EVENT.CUSTOM**: custom events
  sub_event_type
    string    **Definition**:
    Event subcategory.
    **Range**:
    The value can be:
    If the event type is system event, the value can be **SUB_EVENT.OPS** or **SUB_EVENT.PLAN**.
    If the event type is custom event, the value is **SUB_EVENT.CUSTOM**.
    - **SUB_EVENT.OPS**: O&M events
    - **SUB_EVENT.PLAN**: planned events
    - **SUB_EVENT.CUSTOM**: custom events
  event_users.[N]
    array<string>    **Definition**:
    Name of the user who reports the event. It can also be a project ID.
    **Range**:
    N/A
  event_sources.[N]
    array<string>    **Definition**:
    Event source.
    If the event is a system event, the source is the namespace of each service. For details, see "Services Interconnected with Cloud Eye". If the event is a custom event, the event source is defined by the user.
    **Range**:
    N/A
  event_info.[N]
    array<string>    Details about one event monitoring record.
  meta_data.total
    integer    **Definition**
    Total number of records.
    **Range**
    [0,2147483647]
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "event_info": [
    {
      "detail": {
        "content": "{\"resourceSpecCode\":\"kc1.4xlarge.2.linux\",\"enterpriseProjectId\":\"6efb843e-391a-46a8-afc8-7fe51c9dd575\"}",
        "dimensions": [
          {
            "name": "cluster_id",
            "value": "xxxxxxxx002"
          }
        ],
        "event_level": "Minor",
        "event_state": "normal",
        "event_type": "EVENT.SYS",
        "event_user": "",
        "group_id": "",
        "resource_id": "ef8dad27-0488-4de7-bb43-1a0df9806d90",
        "resource_name": "CES-POROS-0001",
        "sub_event_type": "SUB_EVENT.OPS"
      },
      "event_id": "ev1606302402256R6doP5YeZ",
      "event_name": "rebootServer",
      "event_source": "SYS.ECS",
      "time": 1606302400000
    },
    {
      "detail": {
        "content": "{\"resourceSpecCode\":\"kc1.4xlarge.2.linux\",\"enterpriseProjectId\":\"6efb843e-391a-46a8-afc8-7fe51c9dd575\"}",
        "dimensions": [
          {
            "name": "cluster_id",
            "value": "xxxxxxxx002"
          }
        ],
        "event_level": "Minor",
        "event_state": "normal",
        "event_type": "EVENT.SYS",
        "event_user": "",
        "group_id": "",
        "resource_id": "ef8dad27-0488-4de7-bb43-1a0df9806d90",
        "resource_name": "CES-POROS-0001",
        "sub_event_type": "SUB_EVENT.PLAN"
      },
      "event_id": "ev1606296088071wGoAOxVYa",
      "event_name": "rebootServer",
      "event_source": "SYS.ECS",
      "time": 1606296086000
    },
    {
      "detail": {
        "content": "{\"resourceSpecCode\":\"c6.4xlarge.2.linux\",\"enterpriseProjectId\":\"129559eb-f795-4b5f-9e46-cbd43a462362\"}",
        "dimensions": [
          {
            "name": "cluster_id",
            "value": "xxxxxxxx002"
          }
        ],
        "event_level": "Minor",
        "event_state": "normal",
        "event_type": "EVENT.SYS",
        "event_user": "",
        "group_id": "",
        "resource_id": "0bfa63ee-31f5-40a9-b992-50992c80c58a",
        "resource_name": "ndrv2-pod-ops-0001",
        "sub_event_type": "SUB_EVENT.OPS"
      },
      "event_id": "ev1604654426090g7g37E6Yb",
      "event_name": "rebootServer",
      "event_source": "SYS.ECS",
      "time": 1604654425000
    }
  ],
  "event_name": "rebootServer",
  "event_sources": [
    "SYS.ECS"
  ],
  "event_type": "EVENT.SYS",
  "event_users": [
    ""
  ],
  "meta_data": {
    "total": 5
  },
  "sub_event_type": "SUB_EVENT.CUSTOM"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
