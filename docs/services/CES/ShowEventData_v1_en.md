# ShowEventData

This API is used to query the server configuration for a specified event type in a specified time range. You can specify the dimension of data to be queried. This API is provided for SAP Monitor in the HANA scenario to query the server configuration. In other scenarios, the server configuration cannot be queried with this API.

- Service: CES (CES)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/event-data`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --dim.0
    required    string    query    **Definition**
    First-level dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.0=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
  --from
    required    integer    query    **Definition**
    Start time of the query. The value is a UNIX timestamp in milliseconds.
    **Constraints**
    N/A
    **Range**
    The millisecond-level timestamp range is [0,9999999999999].
    **Default Value**
    N/A
  --namespace
    required    string    query    **Definition**
    Service namespace, for example, the namespace of ECS is **SYS.ECS**.
    For details about service namespaces, see [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    The value is in the format of service.item, where **service** and **item** are separated by a period (.).
    **service** and **item** each must start with a letter. They can contain letters, digits, and underscores (_) and allow 3 to 32 characters.
    **Default Value**
    N/A
  --to
    required    integer    query    **Definition**
    End time of the query. The value is a UNIX timestamp in milliseconds.
    **Constraints**
    The value of **from** must be earlier than that of **to**.
    **Range**
    The millisecond-level timestamp range is [0,9999999999999].
    **Default Value**
    N/A
  --type
    required    string    query    **Definition**
    Event type.
    **Constraints**
    N/A
    **Range**
    The value must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 64 characters.
    **Default Value**
    N/A
  --dim.1
    optional    string    query    **Definition**
    Second-level dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.1=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
  --dim.2
    optional    string    query    **Definition**
    Third-level dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.2=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
  --dim.3
    optional    string    query    **Definition**
    Fourth-level dimension of a metric. A maximum of four dimensions are supported. The dimension format is dim.{i}=key,value. A **key,value** example is **instance_id,6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d**.
    For details about the dimension names of each resource, see their service documentation. You can navigate there from [[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/en-us/api-ces/ces_03_0059.html)](tag:hc)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/intl/en-us/api-ces/ces_03_0059.html)](tag:hk)[[Services Interconnected with Cloud Eye](https://support.huaweicloud.com/eu/api-ces/ces_03_0059.html)](tag:hws_eu)[[Services Interconnected with Cloud Eye](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg).
    **Constraints**
    N/A
    **Range**
    Format: dim.3=key,value. **key** and **value** are separated by a comma (,).
    **key** must start with a letter. It can contain letters, digits, underscores (_), and hyphens (-) and allows 1 to 32 characters.
    **value** can contain letters, digits, underscores (_), hyphens (-), periods (.), slashes (/), number signs (#), and parentheses. It cannot start with a hyphen (-) but can start with an asterisk (*) or other allowed characters. It allows 1 to 256 characters.
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CES ShowEventData/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CES ShowEventData/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "dim.0": "value",
    "dim.1": "value",
    "dim.2": "value",
    "dim.3": "value",
    "from": 1,
    "namespace": "value",
    "to": 1,
    "type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CES ShowEventData/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  datapoints.[N].type
    string    **Definition**
    Event type.
    **Range**
    N/A
  datapoints.[N].timestamp
    integer    **Definition**
    Time when the event was reported. The value is a UNIX timestamp, in milliseconds.
    **Range**
    N/A
  datapoints.[N].value
    string    **Definition**
    Server configuration information.
    **Range**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "datapoints": [
    {
      "timestamp": 1450231200000,
      "type": "instance_host_info",
      "value": "20"
    },
    {
      "timestamp": 1450231800000,
      "type": "instance_host_info",
      "value": "30"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
