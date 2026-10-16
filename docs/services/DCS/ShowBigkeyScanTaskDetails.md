# ShowBigkeyScanTaskDetails

查询大key分析详情。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/bigkey-task/{{bigkey_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --bigkey_id
    required    string    path    大key分析任务ID。
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS ShowBigkeyScanTaskDetails --cli-profile=profileName --project_id=value --bigkey_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    大key分析记录ID
  instance_id
    string    实例ID
  status
    string    分析任务状态
  scan_type
    string    分析方式
  created_at
    string    分析任务创建时间,格式为："2020-06-15T02:21:18.669Z"
  started_at
    string    分析任务开始时间,格式为："2020-06-15T02:21:18.669Z"
  finished_at
    string    分析任务结束时间,格式为："2020-06-15T02:21:18.669Z"
  num
    integer    大key的数量
  keys.[N].name
    string    key名称
  keys.[N].type
    string    key类型
  keys.[N].shard
    string    大key所在的分片，仅在实例类型为集群时支持,格式为ip:port
  keys.[N].db
    integer    大key所在的db
  keys.[N].size
    integer    key的value大小。
  keys.[N].unit
    string    key大小的单位。type为string时，单位是：byte；type为list/set/zset/hash时，单位是：count
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2020-06-15T02:21:18.669Z",
  "finished_at": "2020-06-15T02:21:25.588Z",
  "id": "858ee14c-2271-4489-8b82-7bda7459ae3e",
  "instance_id": "5f9057b5-c330-4ee2-8138-7e69896eeec3",
  "keys": [
    {
      "db": 0,
      "name": "dcs-bigkey-test",
      "shard": "192.168.1.134:6379",
      "size": 3000,
      "type": "string",
      "unit": "byte"
    }
  ],
  "scan_type": "manual",
  "started_at": "2020-06-15T02:21:23.534Z",
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4919",
  "error_msg": "Does not support bigkey analyze."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
