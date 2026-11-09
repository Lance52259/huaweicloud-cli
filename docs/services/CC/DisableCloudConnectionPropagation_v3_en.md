# DisableCloudConnectionPropagation

This API is used to disable a cloud connection propagation.

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/disable-propagation`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cloud_connection_id
    required    string    path    Cloud connection ID.
  --domain_id
    required    string    path    Account ID.
  --propagation.attachment_id
    required    string    body    Attachment ID of the cloud connection.
  --propagation.segment_id
    required    string    body    Cloud connection segment ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC DisableCloudConnectionPropagation/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC DisableCloudConnectionPropagation/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "propagation": {
      "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "segment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
    }
  },
  "path": {
    "cloud_connection_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC DisableCloudConnectionPropagation/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  request_id
    string    Request ID.
  propagation.id
    string    Instance ID.
  propagation.domain_id
    string    ID of the account that the instance belongs to.
  propagation.cloud_connection_id
    string    Cloud connection ID.
  propagation.attachment_id
    string    Attachment ID of the cloud connection.
  propagation.segment_id
    string    Cloud connection segment ID.
  propagation.state
    string    Cloud connection propagation status.
    - **AVAILABLE**
    - **CREATING**
    - **UPDATING**
    - **DELETING**
    - **FAILED**
    - **DELETED**
  propagation.created_at
    string    Time when the resource was created. The UTC time is in the *yyyy-MM-ddTHH:mm:ss* format.
  propagation.updated_at
    string    Time when the resource was updated. The UTC time must be in the *yyyy-MM-ddTHH:mm:ss* format.
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "propagation": {
    "attachment_id": "8beadcb2-9d39-4a69-adeb-be7b42a88f9f",
    "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
    "created_at": "2024-06-05T07:08:09.479Z",
    "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
    "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "segment_id": "fec6b8c2-e4f7-4aa0-99f2-3f21061ee533",
    "state": "AVAILABLE",
    "updated_at": "2024-06-05T07:08:09.479Z"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
