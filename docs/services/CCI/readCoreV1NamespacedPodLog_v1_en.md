# readCoreV1NamespacedPodLog

This API is used to query the logs of a specified pod.

- Service: CCI (CCI)
- API Version: v1
- Request: `GET /api/v1/namespaces/{{namespace}}/pods/{{name}}/log`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --name
    required    string    path    name of the Pod
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --container
    optional    string    query    The container for which to stream logs. Defaults to only containerif there is one container in the pod.
  --follow
    optional    boolean    query    Follow the log stream of the pod. Defaults to false.
  --insecureSkipTLSVerifyBackend
    optional    boolean    query    insecureSkipTLSVerifyBackend indicates that the apiserver shouldnot confirm the validity of the serving certificate of the backend it is connectingto. This will make the HTTPS connection between the apiserver and the backendinsecure. This means the apiserver cannot verify the log data it is receivingcame from the real kubelet. If the kubelet is configured to verify the apiserver'sTLS credentials, it does not mean the connection to the real kubelet is vulnerableto a man in the middle attack (e.g. an attacker could not intercept the actuallog data coming from the real kubelet).
  --limitBytes
    optional    integer    query    If set, the number of bytes to read from the server before terminatingthe log output. This may not display a complete final line of logging, andmay return slightly more or slightly less than the specified limit.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
  --previous
    optional    boolean    query    Return previous terminated container logs. Defaults to false.
  --sinceSeconds
    optional    integer    query    A relative time in seconds before the current time from which toshow logs. If this value precedes the time a pod was started, only logs sincethe pod start will be returned. If this value is in the future, no logs willbe returned. Only one of sinceSeconds or sinceTime may be specified.
  --tailLines
    optional    integer    query    If set, the number of lines from the end of the logs to show. Ifnot specified, logs are shown from the creation of the container or sinceSecondsor sinceTime
  --timestamps
    optional    boolean    query    If true, add an RFC3339 or RFC3339Nano timestamp at the beginningof every line of log output. Defaults to false.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCI readCoreV1NamespacedPodLog/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCI readCoreV1NamespacedPodLog/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "name": "value",
    "namespace": "value"
  },
  "query": {
    "container": "value",
    "follow": true,
    "insecureSkipTLSVerifyBackend": true,
    "limitBytes": 1,
    "pretty": "value",
    "previous": true,
    "sinceSeconds": 1,
    "tailLines": 1,
    "timestamps": true
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCI readCoreV1NamespacedPodLog/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
