# CreateSecurityAssignedQueue

分配队列资源给指定空间。

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/security/permission/queue/assigned-source`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
  --cluster_id
    optional    string    body    集群id。
  --conn_id
    optional    string    body    数据连接id。
  --description
    optional    string    body    当前空间分配资源附加的描述信息。
  --queue_name.[N]
    optional    array<string>    body    队列名称。
  --source_type
    optional    string    body    队列资源服务(当前只支持mrs、dli)。
```

## 请求示例

1. 执行 `hcloud DataArtsStudio CreateSecurityAssignedQueue --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio CreateSecurityAssignedQueue --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cluster_id": "value",
    "conn_id": "value",
    "description": "value",
    "queue_name": [
      {}
    ],
    "source_type": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DataArtsStudio CreateSecurityAssignedQueue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].id
    string    队列资源id。
  [N].source_type
    string    队列资源服务名称。
  [N].queue_name
    string    队列名称。
  [N].queue_type
    string    队列类型。
  [N].queue_attr
    integer    队列属性(0:默认,1:实时队列,2:离线队列), 当前只有yarn队列涉及。
  [N].conn_id
    string    数据连接id。
  [N].conn_name
    string    数据连接名称。
  [N].cluster_id
    string    集群id。
  [N].cluster_name
    string    集群名称。
  [N].create_time
    integer    队列加入此空间的时间。
  [N].create_user
    string    队列加入此的操作人。
  [N].update_time
    integer    当前空间下管理的队列更新时间。
  [N].update_user
    string    当前空间下管理的队列更新人。
  [N].project_id
    string    项目id。
  [N].description
    string    当前空间分配资源附加的描述信息。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "cluster_id": "ec26b187-626a-4e89-bd1f-6824fbcfb2b6",
    "cluster_name": "mrs_noauth_autotest_do_not_del",
    "conn_id": "8e2bd0e9aa24401ea1a8edf83cd50323",
    "conn_name": "ranger_0324_noauth",
    "create_time": 1712493119159,
    "create_user": "ei_dayu_xxxx_01",
    "description": "",
    "id": "8c92991966c1456b9175f3c93a08ee4e",
    "project_id": "0833a5737480d53b2f25c010dc1a7b88-workspace-f7bc8f2a71524d268c4293974e3dc35b",
    "queue_attr": 0,
    "queue_name": "root.dgc_test",
    "queue_type": "yarn",
    "source_type": "mrs",
    "update_time": null,
    "update_user": null
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DLS.1000",
  "error_msg": "process failed"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
