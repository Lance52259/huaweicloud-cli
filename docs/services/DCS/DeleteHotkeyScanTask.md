# DeleteHotkeyScanTask

删除热key分析任务。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`DELETE /v2/{{project_id}}/instances/{{instance_id}}/hotkey-task/{{hotkey_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --hotkey_id
    required    string    path    热key分析任务ID。
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud DCS DeleteHotkeyScanTask --cli-profile=profileName --project_id=value --hotkey_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    热key分析记录ID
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
    integer    热key的数量
  keys.[N].name
    string    key名称
  keys.[N].type
    string    key类型
  keys.[N].shard
    string    热key所在的分片，仅在实例类型为集群时支持,格式为ip:port
  keys.[N].db
    integer    热key所在的db
  keys.[N].size
    integer    key的value大小。
  keys.[N].unit
    string    key大小的单位。type为string时，单位是：byte；type为list/set/zset/hash时，单位是：count
  keys.[N].freq
    integer    表示某个key在一段时间的访问频度，会随着访问的频率而变化。
    
    该值并不是简单的访问频率值，而是一个基于概率的对数计数器结果，最大为255(可表示100万次访问)，超过255后如果继续频繁访问该值并不会继续增大，同时默认如果每过一分钟没有访问，该值会衰减1。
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
      "freq": 4,
      "name": "dcs-hotkey-test",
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
  "error_code": "DCS.4922",
  "error_msg": "Does not support hotkey analyze."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
