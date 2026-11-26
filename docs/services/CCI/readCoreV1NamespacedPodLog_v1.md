# readCoreV1NamespacedPodLog

查询Pod的日志。

- 云服务：CCI（CCI）
- 接口版本：v1
- 请求方式：`GET /api/v1/namespaces/{{namespace}}/pods/{{name}}/log`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    path    name of the Pod
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --container
    optional    string    query    The container for which to stream logs. Defaults to only container if there is one container in the pod.
  --follow
    optional    boolean    query    Follow the log stream of the pod. Defaults to false.
  --insecureSkipTLSVerifyBackend
    optional    boolean    query    insecureSkipTLSVerifyBackend indicates that the apiserver should not confirm the validity of the serving certificate of the backend it is connecting to.  This will make the HTTPS connection between the apiserver and the backend insecure. This means the apiserver cannot verify the log data it is receiving came from the real kubelet.  If the kubelet is configured to verify the apiserver's TLS credentials, it does not mean the connection to the real kubelet is vulnerable to a man in the middle attack (e.g. an attacker could not intercept the actual log data coming from the real kubelet).
  --limitBytes
    optional    integer    query    If set, the number of bytes to read from the server before terminating the log output. This may not display a complete final line of logging, and may return slightly more or slightly less than the specified limit.
  --pretty
    optional    string    query    If 'true', then the output is pretty printed.
  --previous
    optional    boolean    query    Return previous terminated container logs. Defaults to false.
  --sinceSeconds
    optional    integer    query    A relative time in seconds before the current time from which to show logs. If this value precedes the time a pod was started, only logs since the pod start will be returned. If this value is in the future, no logs will be returned. Only one of sinceSeconds or sinceTime may be specified.
  --tailLines
    optional    integer    query    If set, the number of lines from the end of the logs to show. If not specified, logs are shown from the creation of the container or sinceSeconds or sinceTime
  --timestamps
    optional    boolean    query    If true, add an RFC3339 or RFC3339Nano timestamp at the beginning of every line of log output. Defaults to false.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCI readCoreV1NamespacedPodLog/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCI readCoreV1NamespacedPodLog/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCI readCoreV1NamespacedPodLog/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
