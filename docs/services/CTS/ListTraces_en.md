# ListTraces

This API is used to query records of operations on resources in the last seven days.

- Service: CTS (CTS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/traces`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --trace_type
    required    string    query    Trace type.
    The value can be **system** (management trace) or **data** (data trace).
    The default value is **system**.
  --access_key_id
    optional    string    query    ID of the access key used to query traces. It contains temporary access credentials and permanent access keys.
  --enterprise_project_id
    optional    string    query    ID of an enterprise project whose traces are to be queried.
  --from
    optional    integer    query    UTC millisecond timestamp of the query start time. The value contains 13 numbers and the default value is the timestamp of the last hour. Traces generated after the specified timestamp will be queried. The parameters **from** and **to** should be used together.
  --limit
    optional    integer    query    Number of traces to query. The default value is 10 and the maximum value is 200.
  --next
    optional    string    query    This parameter is used to query traces generated earlier than its specified value. The value can be that of **marker** in the response.
    **next** can be used with **from** and **to**.
    Traces generated in the overlap of the two time ranges specified respectively by **next** and by **from** and **to** will be returned.
  --resource_id
    optional    string    query    Cloud resource whose traces are to be queried.
    This parameter is valid only when **trace_type** is set to **system**.
  --resource_name
    optional    string    query    Name of a resource whose traces are to be queried.
    This parameter is valid only when **trace_type** is set to **system**.
    The value can contain uppercase letters.
  --resource_type
    optional    string    query    Type of a resource whose traces are to be queried.
    This parameter is valid only when **trace_type** is set to **system**.
  --service_type
    optional    string    query    Cloud service whose traces are to be queried. The value must be the abbreviation of a cloud service that has been connected with CTS. It is a word composed of uppercase letters.
    This parameter is valid only when **trace_type** is set to **system**.
    For cloud services that have been connected with CTS, see section "Supported Services and Operation Lists" in the *Cloud Trace Service User Guide*.
  --to
    optional    integer    query    UTC millisecond timestamp of the query end time. The value contains 13 numbers and the default value is the timestamp of the current time. Traces generated before the specified timestamp will be queried. The parameters **to** and **from** should be used together.
  --trace_id
    optional    string    query    Trace ID. If this parameter is specified, other query criteria will not take effect.
    This parameter is valid only when **trace_type** is set to **system**.
  --trace_name
    optional    string    query    Trace name.
    This parameter is valid only when **trace_type** is set to **system**.
    The value can contain uppercase letters.
  --trace_rating
    optional    string    query    Trace status. The value can be **normal**, **warning**, or **incident**.
    This parameter is valid only when **trace_type** is set to **system**.
  --tracker_name
    optional    string    query    When **trace_type** is set to **system**, the value of this parameter is **system**.
    When **trace_type** is set to **data**, set this parameter to the name of a data tracker to query the traces recorded by this tracker.
  --user
    optional    string    query    Name of a user whose traces are to be queried.
    This parameter is valid only when **trace_type** is set to **system**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CTS ListTraces --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CTS ListTraces --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "access_key_id": "value",
    "enterprise_project_id": "value",
    "from": 1,
    "limit": 1,
    "next": "value",
    "resource_id": "value",
    "resource_name": "value",
    "resource_type": "value",
    "service_type": "value",
    "to": 1,
    "trace_id": "value",
    "trace_name": "value",
    "trace_rating": "value",
    "trace_type": "value",
    "tracker_name": "value",
    "user": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CTS ListTraces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  traces.[N].resource_id
    string    ID of the cloud resource on which the recorded operation was performed.
  traces.[N].trace_name
    string    Trace name. The value contains 1 to 64 characters and must start with a letter. Only letters, numbers, hyphens (-), underscores (_), and periods (.) are allowed.
  traces.[N].trace_rating
    string    Trace status. The value can be **normal**, **warning**, or **incident**.
  traces.[N].trace_type
    string    Trace source. For management traces, the value can be **ApiCall**, **ConsoleAction**, or **SystemAction**.For data traces, the value can be **ObsSDK** or **ObsAPI**.
  traces.[N].request
    string    Request body of the recorded operation.
  traces.[N].response
    string    Response body of the recorded operation.
  traces.[N].code
    string    Returned HTTP status code of the recorded operation.
  traces.[N].api_version
    string    Version of the API called in the trace.
  traces.[N].message
    string    Remarks added by other cloud services to the trace.
  traces.[N].record_time
    integer    Timestamp when a trace was recorded by CTS.
  traces.[N].trace_id
    string    Trace ID. The value is the UUID generated by the system.
  traces.[N].time
    integer    Timestamp when a trace was generated.
  traces.[N].user.id
    string    User ID. For details, see section "Obtaining the Account ID and Project ID" in *Cloud Trace Service API Reference*.
  traces.[N].user.name
    string    user name.
  traces.[N].user.user_name
    string    user name.
  traces.[N].user.domain.id
    string    Account ID. For details, see section "Obtaining the Account ID and Project ID" in *Cloud Trace Service API Reference*.
  traces.[N].user.domain.name
    string    Account name.
  traces.[N].user.account_id
    string    Account ID. For details, see section "Obtaining an Account ID and Project ID" in Cloud Trace Service API Reference.
  traces.[N].user.access_key_id
    string    Access key ID.
  traces.[N].user.principal_urn
    string    URN of the operator.
    - For an IAM user, the format is iam::<account-id>:user:<user-name>.
    - For an IAM delegated account, the format is sts::sts::<account-id>:assumed-agency:<agency-name>/<agency-session-name>.
    - For an IAM federated identity, the format is sts::<account-id>:external-user:<idp_id>/<user-session-name>.
  traces.[N].user.principal_id
    string    ID of the operator.
    - For an IAM user, the format is <user-id>.
    - For an IAM delegated account, the format is <agency-id>:<agency-session-name>.
    - For an IAM federated identity, the format is <idp_id>:<user-session-name>.
  traces.[N].user.principal_is_root_user
    string    Whether the operator is a root user.
    - If the value is true, the operator is a root user.
    - If the value is false, the operator is an IAM delegated account, federated identity, or non-root user.
  traces.[N].user.type
    string    Operator identity type.
  traces.[N].user.invoked_by.[N]
    array<string>    Name of the service that sends the request. For operations on the console, the value is ["service.console"].
  traces.[N].user.session_context.attributes.created_at
    string    Time when a temporary security credential is issued.
  traces.[N].user.session_context.attributes.mfa_authenticated
    string    Time when a temporary security credential is issued.
  traces.[N].service_type
    string    Cloud service on which the recorded operation was performed. The value must be the acronym of a cloud service that has been connected with CTS. It is a word composed of uppercase letters.
  traces.[N].resource_type
    string    Type of the resource on which the recorded operation was performed.
  traces.[N].source_ip
    string    IP address of the tenant who performed the operation that triggered the trace.
  traces.[N].resource_name
    string    Name of the resource on which the recorded operation was performed.
  traces.[N].request_id
    string    ID of the request of the recorded operation.
  traces.[N].location_info
    string    Information required for fault locating after a request error occurred.
  traces.[N].endpoint
    string    Endpoint in the details page URL of the cloud resource on which the recorded operation was performed.
  traces.[N].resource_url
    string    Details page URL (excluding the endpoint) of the cloud resource on which the recorded operation was performed.
  traces.[N].enterprise_project_id
    string    ID of the enterprise project to which the resource belongs.
  traces.[N].resource_account_id
    string    ID of the account to which the resource belongs. This parameter has a value only when the resource is operated across tenants.
  traces.[N].read_only
    boolean    Whether a user request is read-only.
  traces.[N].operation_id
    string    Operation ID of the trace.
  meta_data.count
    integer    Number of returned traces.
  meta_data.marker
    string    ID of the last trace returned. The value of this parameter can be used as the value of **next**. If the value of **marker** is **null**, all traces have been returned under the specified query criteria.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "meta_data": {
    "count": 2,
    "marker": "e001ccb8-bc09-11e6-b2cc-2640a43cc6e8"
  },
  "traces": [
    {
      "api_version": "2.0",
      "code": 200,
      "record_time": 1481066128032,
      "resource_id": "d502809d-0d1d-41ce-9690-784282142ccc",
      "resource_name": "192.144.163.1",
      "resource_type": "eip",
      "response": {
        "code": "VPC.0514",
        "message": "Update port fail."
      },
      "service_type": "VPC",
      "time": 1472148708232,
      "trace_id": "e001ccb9-bc09-11e6-b00b-4b2a61338db6",
      "trace_name": "deleteEip",
      "trace_rating": "warning",
      "trace_type": "ConsoleAction",
      "user": {
        "domain": {
          "id": "ded649d814464428ba89d04d7955c93e",
          "name": "xxx"
        },
        "name": "xxx"
      }
    },
    {
      "api_version": "2.0",
      "code": 200,
      "record_time": 1481066128032,
      "resource_id": "d502809d-0d1d-41ce-9690-784282142ccc",
      "resource_name": "192.144.163.1",
      "resource_type": "eip",
      "response": {
        "code": "VPC.0514",
        "message": "Update port fail."
      },
      "service_type": "VPC",
      "time": 1472148708232,
      "trace_id": "e001ccb8-bc09-11e6-b2cc-2640a43cc6e8",
      "trace_name": "deleteEip",
      "trace_rating": "warning",
      "trace_type": "ConsoleAction",
      "user": {
        "domain": {
          "id": "ded649d814464428ba89d04d7955c93e",
          "name": "xxx"
        },
        "name": "xxx"
      }
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
