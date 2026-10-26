# ListEvents

This API is used to query the event list, including system events and custom events.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/events`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --event_name
    optional    string    query    **Definition**
    Event name, which can be the name of a system event or a custom event.
    **Constraints**
    N/A
    **Range**
    The value must start with a letter. It can contain letters, digits, and underscores (_) and allows 1 to 64 characters.
    **Default Value**
    N/A
  --event_type
    optional    string    query    **Definition**
    Event type.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **EVENT.SYS**: system events.
    - **EVENT.CUSTOM**: custom events.
    **Default Value**
    N/A
  --from
    optional    integer    query    **Definition**
    Start time of the query. The value is a UNIX timestamp in milliseconds.
    **Constraints**
    N/A
    **Range**
    The millisecond-level timestamp range is [1111111111111,9999999999999].
    **Default Value**
    N/A
  --limit
    optional    integer    query    **Definition**
    Maximum number of records that can be queried at a time.
    **Constraints**
    N/A
    **Range**
    [1,100]
    **Default Value**
    100
  --start
    optional    string    query    **Definition**
    Pagination start value.
    **Constraints**
    N/A
    **Range**
    **0** or a positive integer.
    **Default Value**
    0
  --sub_event_type
    optional    string    query    **Definition**
    Event subtype.
    **Constraints**
    N/A
    **Range**
    The value can be:
    - **SUB_EVENT.OPS**: O&M events.
    - **SUB_EVENT.PLAN**: planned events.
    - **SUB_EVENT.CUSTOM**: custom events.
    **Default Value**
    N/A
  --to
    optional    integer    query    **Definition**
    End time of the query. The value is a UNIX timestamp in milliseconds.
    **Constraints**
    The value of **from** must be earlier than that of **to**.
    **Range**
    The millisecond-level timestamp range is [1111111111111,9999999999999].
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ListEvents/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ListEvents/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "event_name": "value",
    "event_type": "value",
    "from": 1,
    "limit": 1,
    "start": "value",
    "sub_event_type": "value",
    "to": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ListEvents/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  events.[N].event_name
    string    **Definition**
    Event name.
    **Range**
    N/A
  events.[N].event_type
    string    **Definition**
    Event type.
    **Range**
    The value can be:
    - **EVENT.SYS**: system events.
    - **EVENT.CUSTOM**: custom events.
  events.[N].sub_event_type
    string    **Definition**
    Event subtype.
    **Range**
    The value can be:
    - **SUB_EVENT.OPS**: O&M events.
    - **SUB_EVENT.PLAN**: planned events.
    - **SUB_EVENT.CUSTOM**: custom events.
  events.[N].event_count
    integer    **Definition**
    Number of times that the event occurs within the specified time range.
    **Range**
    N/A
  events.[N].latest_occur_time
    integer    **Definition**
    Time when the event last occurred.
    **Range**
    N/A
  events.[N].latest_event_source
    string    **Definition**
    Event source. If the event is a system event, the source is the namespace of each service.
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg). If the event is a custom event, the event source is defined by the user.
    **Range**
    N/A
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
  "events": [
    {
      "event_count": 5,
      "event_name": "rebootServer",
      "event_type": "EVENT.SYS",
      "latest_event_source": "SYS.ECS",
      "latest_occur_time": 1606302400000,
      "sub_event_type": "SUB_EVENT.OPS"
    },
    {
      "event_count": 6,
      "event_name": "deleteVolume",
      "event_type": "EVENT.SYS",
      "latest_event_source": "SYS.EVS",
      "latest_occur_time": 1606300359126,
      "sub_event_type": "SUB_EVENT.PLAN"
    },
    {
      "event_count": 4,
      "event_name": "event_001",
      "event_type": "EVENT.CUSTOM",
      "latest_event_source": "TEST.System",
      "latest_occur_time": 1606499035522,
      "sub_event_type": "SUB_EVENT.CUSTOM"
    }
  ],
  "meta_data": {
    "total": 10
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
