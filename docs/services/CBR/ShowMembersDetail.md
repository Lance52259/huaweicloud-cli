# ShowMembersDetail

获取备份共享成员的列表信息

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/backups/{{backup_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --backup_id
    required    string    path    备份id
  --dest_project_id
    optional    string    query    接受备份共享的项目id
  --image_id
    optional    string    query    接受的共享备份副本注册的镜像id
  --limit
    optional    integer    query    每页显示的条目数量，正整数
  --marker
    optional    string    query    上一次查询最后一条的id，仅支持uuid
  --offset
    optional    integer    query    偏移值，正整数
  --sort
    optional    string    query    sort的内容为一组由逗号分隔的属性及可选排序方向组成，形如<key1>[:<direction>],<key2>[:<direction>],其中direction的取值为asc (升序) 或 desc (降序),如没有传入direction参数，默认为降序，sort内容的长度限制为255个字符。
  --status
    optional    string    query    备份共享状态
  --vault_id
    optional    string    query    目标端接受共享备份的存储库id，仅支持uuid
```

## 请求示例

1. 执行 `hcloud CBR ShowMembersDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR ShowMembersDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "backup_id": "value",
    "project_id": "value"
  },
  "query": {
    "dest_project_id": "value",
    "image_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "sort": "value",
    "status": "value",
    "vault_id": "value"
  }
}
```

```bash
hcloud CBR ShowMembersDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  members.[N].status
    string    共享状态
  members.[N].created_at
    string    共享时间，例如:"2020-02-05T10:38:34.209782"
  members.[N].updated_at
    string    更新时间，例如:"2020-02-05T10:38:34.209782"
  members.[N].backup_id
    string    备份副本id
  members.[N].image_id
    string    接受的共享备份副本注册的镜像id
  members.[N].dest_project_id
    string    接受备份共享的项目id
  members.[N].vault_id
    string    目标端接受共享备份的存储库id
  members.[N].id
    string    共享记录id
  count
    integer    备份共享成员数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 50,
  "members": [
    {
      "backup_id": "0b07081e-3ec7-4e77-8571-54e2947da422",
      "created_at": "2020-02-05T10:38:34.209782",
      "dest_project_id": "075e6035d300d48c2fd0c00b78b71ebf",
      "id": "3c5a3015-c3a0-4dc6-a1e2-917b90f62319",
      "image_id": null,
      "status": "pending",
      "updated_at": null,
      "vault_id": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
