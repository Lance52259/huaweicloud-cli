# connectCoreV1PostNamespacedPodExec

进入容器执行命令。

- 云服务：CCI（CCI）
- 接口版本：v1
- 请求方式：`POST /api/v1/namespaces/{{namespace}}/pods/{{name}}/exec`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    path    name of the PodExecOptions
  --namespace
    required    string    path    object name and auth scope, such as for teams and projects
  --command
    optional    string    query    Command is the remote command to execute. argv array. Not executed within a shell.
  --container
    optional    string    query    Container in which to execute the command. Defaults to only container if there is only one container in the pod.
  --stderr
    optional    boolean    query    Redirect the standard error stream of the pod for this call. Defaults to true.
  --stdin
    optional    boolean    query    Redirect the standard input stream of the pod for this call. Defaults to false.
  --stdout
    optional    boolean    query    Redirect the standard output stream of the pod for this call. Defaults to true.
  --tty
    optional    boolean    query    TTY if true indicates that a tty will be allocated for the exec call. Defaults to false.
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CCI connectCoreV1PostNamespacedPodExec/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CCI connectCoreV1PostNamespacedPodExec/v1 --skeleton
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
    "command": "value",
    "container": "value",
    "stderr": true,
    "stdin": true,
    "stdout": true,
    "tty": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CCI connectCoreV1PostNamespacedPodExec/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
