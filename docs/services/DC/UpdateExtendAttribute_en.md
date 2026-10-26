# UpdateExtendAttribute

This API is used to update extended parameters for reliability on a virtual interface, such as **min_rx_interval**, **min_tx_interval**, and **detect_multiplier**.

- Service: DC (DC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/dcaas/virtual-interfaces/{{virtual_interface_id}}/extend-attributes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --virtual_interface_id
    required    string    path    Specifies the virtual interface ID.
  --extend_attribute.detect_multiplier
    optional    integer    body    Specifies the number of detection retries.
  --extend_attribute.ha_mode
    optional    string    body    Specifies the availability detection mode of the virtual interface. The value can be:
    - **auto_single**: automatic single-hop BFD
    - **auto_multi**: automatic multi-hop BFD
    - **static_single**: static single-hop BFD
    - **static_multi**: static multi-hop BFD
    - **enhance_nqa**: enhanced NQA
  --extend_attribute.ha_type
    optional    string    body    Specifies the availability detection type of the virtual interface. The value can be:
    - **nqa**: network quality analysis
    - **bfd**: bidirectional forwarding detection
  --extend_attribute.ipv6_local_disclaim
    optional    integer    body    Specifies the local identifier of the static IPv6 BFD session.
  --extend_attribute.ipv6_remote_disclaim
    optional    integer    body    Specifies the remote identifier of the static IPv6 BFD session.
  --extend_attribute.local_disclaim
    optional    integer    body    Specifies the local identifier of the static BFD session.
  --extend_attribute.min_rx_interval
    optional    integer    body    Specifies how often the system receives detection packets, in milliseconds.
    - If you set **ha_type** to **nqa**, the system rounds up your input time to the nearest full second. For instance, entering 1500 milliseconds sets the interval to 2 seconds.
    - If you set **ha_type** to **bfd**, the system uses the input time (in milliseconds) as the interval. The value ranges from 200 ms to 1000 ms.
  --extend_attribute.min_tx_interval
    optional    integer    body    Specifies how often the system sends detection packets, in milliseconds.
    - If you set **ha_type** to **nqa**, the system rounds up your input time to the nearest full second. For instance, entering 1500 milliseconds sets the interval to 2 seconds.
    - If you set **ha_type** to **bfd**, the system uses the input time (in milliseconds) as the interval. The value ranges from 200 ms to 1000 ms.
  --extend_attribute.remote_disclaim
    optional    integer    body    Specifies the remote identifier of the static BFD session.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC UpdateExtendAttribute --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC UpdateExtendAttribute --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "extend_attribute": {
      "detect_multiplier": 1,
      "ha_mode": "value",
      "ha_type": "value",
      "ipv6_local_disclaim": 1,
      "ipv6_remote_disclaim": 1,
      "local_disclaim": 1,
      "min_rx_interval": 1,
      "min_tx_interval": 1,
      "remote_disclaim": 1
    }
  },
  "path": {
    "project_id": "value",
    "virtual_interface_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC UpdateExtendAttribute --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  extend_attribute
    string    -
  extend_attribute.detect_multiplier
    integer    Specifies the number of detection retries.
  extend_attribute.ha_mode
    string    Specifies the availability detection mode of the virtual interface. The value can be:
    - **auto_single**: automatic single-hop BFD
    - **auto_multi**: automatic multi-hop BFD
    - **static_single**: static single-hop BFD
    - **static_multi**: static multi-hop BFD
    - **enhance_nqa**: enhanced NQA
  extend_attribute.ha_type
    string    Specifies the availability detection type of the virtual interface. The value can be:
    - **nqa**: network quality analysis
    - **bfd**: bidirectional forwarding detection
  extend_attribute.ipv6_local_disclaim
    integer    Specifies the local identifier of the static IPv6 BFD session.
  extend_attribute.ipv6_remote_disclaim
    integer    Specifies the remote identifier of the static IPv6 BFD session.
  extend_attribute.local_disclaim
    integer    Specifies the local identifier of the static BFD session.
  extend_attribute.min_rx_interval
    integer    Specifies how often the system receives detection packets, in milliseconds.
    - If you set **ha_type** to **nqa**, the system rounds up your input time to the nearest full second. For instance, entering 1500 milliseconds sets the interval to 2 seconds.
    - If you set **ha_type** to **bfd**, the system uses the input time (in milliseconds) as the interval. The value ranges from 200 ms to 1000 ms.
  extend_attribute.min_tx_interval
    integer    Specifies how often the system sends detection packets, in milliseconds.
    - If you set **ha_type** to **nqa**, the system rounds up your input time to the nearest full second. For instance, entering 1500 milliseconds sets the interval to 2 seconds.
    - If you set **ha_type** to **bfd**, the system uses the input time (in milliseconds) as the interval. The value ranges from 200 ms to 1000 ms.
  extend_attribute.remote_disclaim
    integer    Specifies the remote identifier of the static BFD session.
  request_id
    string    Specifies the request ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "extend_attribute": {
    "detect_multiplier": 5,
    "ha_mode": "auto_single",
    "ha_type": "nqa",
    "ipv6_local_disclaim": 500,
    "ipv6_remote_disclaim": 500,
    "local_disclaim": 500,
    "min_rx_interval": 1000,
    "min_tx_interval": 1000,
    "remote_disclaim": 500
  },
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
