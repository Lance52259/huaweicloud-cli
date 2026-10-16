# ListPipelines

该接口用于查询pipeline列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/listpipelines`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
  --limit
    optional    string    query    指定查询个数，默认值为10。
  --offset
    optional    string    query    指定查询起始值，默认值为0。
```

## 请求示例

```bash
hcloud CSS ListPipelines/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  pipelines.[N].name
    string    配置文件名称。
  pipelines.[N].status
    string    pipeline状态。
  pipelines.[N].keepAlive
    boolean    是否开启常驻。
  pipelines.[N].events
    string    事件只有在“工作中”状态才可以实时查看（需要手动刷新），“已停止”状态请到output端查看迁移数据量。
  pipelines.[N].updateAt
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipelines": [
    {
      "events": "xxxxxxxx",
      "keepAlive": false,
      "name": "conf1",
      "status": "stopped",
      "updateAt": "2021-09-29T02:44:44"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
