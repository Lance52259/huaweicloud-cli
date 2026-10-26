# ShowRaspServerDetail

This API is used to query Java applications of a server. It queries the Java application status list of a server.

- Service: HSS (HSS)
- API Version: v5
- Request: `GET /v5/{{project_id}}/rasp/servers/{{host_id}}/applications`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    path    Server ID
  --limit
    required    integer    query    **Definition**
    Number of records displayed on each page.
    **Constraints**
    Mandatory.
    **Range**
    Value range: 10 to 200
    **Default Value**
    10
  --offset
    required    integer    query    **Definition**
    Offset, which specifies the start position of the record to be returned.
    **Constraints**
    N/A
    **Range**
    The value range is 0 to 2,000,000.
    **Default Value**
    N/A
  --app_protect_status
    optional    integer    query    Protection status of a Java application. The options are as follows:
    - 0: unprotected
    - 1: Protection failed.
    - 2: protected
  --enterprise_project_id
    optional    string    query    **Definition**
    Enterprise project ID, which is used to filter assets in different enterprise projects. For details, see [Obtaining an Enterprise Project ID](hss_02_0027.xml).
    To query assets in all enterprise projects, set this parameter to **all_granted_eps**.
    **Constraints**
    You need to set this parameter only after the enterprise project function is enabled.
    **Range**
    The value can contain 1 to 256 characters.
    **Default Value**
    **0**: default enterprise project.
  --keyword
    optional    string    query    Search keyword.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud HSS ShowRaspServerDetail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud HSS ShowRaspServerDetail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_protect_status": 1,
    "enterprise_project_id": "value",
    "keyword": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud HSS ShowRaspServerDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_num
    integer    Total
  data_list.[N].web_midware
    string    Web middleware name
  data_list.[N].jdk_version
    string    JDK version
  data_list.[N].port_list.[N]
    array<integer>    List of ports listened by Java applications
  data_list.[N].pid
    integer    process id
  data_list.[N].cmd_line
    string    Start command
  data_list.[N].error_info
    string    Dynamic access error information
  data_list.[N].start_time
    string    Application startup time, in milliseconds (ms)
  data_list.[N].app_protect_status
    integer    Java application protection status. The options are as follows:
    - 0: unprotected
    - 1: Protection failed.
    - 2: The manual protection is successful.
    - 3: Automatic protection succeeded.
  data_list.[N].chk_feature_name
    string    Detection rule ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data_list": [
    {
      "app_protect_status": 2,
      "chk_feature_name": "xx",
      "cmd_line": "/root/secsoter/HSS/jdk-11.0.8/bin/java -Dlog.dir=/root/secsoter/HSS/logs -javaagent:/root/secsoter/HSS/secsoter.jar=socketType=0,socketFile=/root/secsoter/HSS/socket/secsoter.sock,iVersion=V1 -jar rasp-vulns-0.0.1-SNAPSHOT.jar",
      "error_info": "",
      "jdk_version": "11.0.8",
      "pid": 2111724,
      "port_list": [
        10008
      ],
      "start_time": "1735817514000",
      "web_midware": "unknow"
    }
  ],
  "total_num": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
