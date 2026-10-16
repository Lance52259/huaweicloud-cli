# RestartCluster

重启集群接口。

- 云服务：CDM（CDM）
- 接口版本：v1
- 请求方式：`POST /v1.1/{{project_id}}/clusters/{{cluster_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud CDM RestartCluster --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CDM RestartCluster --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "restart": {
      "group": "value",
      "instance": "value",
      "restartDelayTime": 1,
      "restartLevel": "value",
      "restartMode": "value",
      "type": "value"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CDM RestartCluster --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
