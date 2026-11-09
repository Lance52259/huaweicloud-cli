# RestartCluster

重启集群接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/clusters/{{cluster_id}}/action`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
  --restart.type
    required    string    body    集群节点类型，只支持“cdm”
  --restart.group
    optional    string    body    预留字段，“restartLevel” 为“SERVICE”时，“group”必填，填空字串。
  --restart.instance
    optional    string    body    预留字段，“restartLevel” 为“SERVICE”时，“instance”必填，填空字串。
  --restart.restartDelayTime
    optional    integer    body    重启时延，单位：秒
  --restart.restartLevel
    optional    string    body    重启级别：
    - SERVICE：重启服务。
    - VM：重启虚拟机。
    
    默认值为“SERVICE”。
  --restart.restartMode
    optional    string    body    重启类型：
    - IMMEDIATELY：立即重启。
    - FORCELY：强制重启。
    - SOFTLY：一般重启。
    
    默认值为“IMMEDIATELY”。强制重启业务进程会中断，并重启集群的虚拟机。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CDM RestartCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM RestartCluster --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "restart": {
      "group": "\"\"",
      "instance": "\"\"",
      "restartDelayTime": 0,
      "restartLevel": "SERVICE",
      "restartMode": "IMMEDIATELY",
      "type": "cdm"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CDM RestartCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  jobId
    string    作业ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobId": "ff8080815e59d92d015e5b27ccb0004d"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
