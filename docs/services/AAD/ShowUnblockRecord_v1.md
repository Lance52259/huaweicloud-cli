# ShowUnblockRecord

查询租户解封记录

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/unblockservice/{{domain_id}}/unblock-record`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户id
  --end_time
    required    integer    query    结束时间
  --start_time
    required    integer    query    开始时间
```

## 请求示例

```bash
hcloud AAD ShowUnblockRecord/v1 --cli-profile=profileName --domain_id=value --end_time=1 --start_time=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  unblock_record.[N].ip
    string    ip地址
  unblock_record.[N].executor
    string    执行者
  unblock_record.[N].block_id
    integer    封堵id
  unblock_record.[N].blocking_time
    integer    封堵时间
  unblock_record.[N].unblocking_time
    integer    解封时间
  unblock_record.[N].unblock_type
    string    解封类型。manual：人工；automatic：自动
  unblock_record.[N].status
    string    状态。unblocking：解封中；success：成功；failed：失败
  unblock_record.[N].sort_time
    integer    时间
  total
    integer    总数
  domain_id
    string    租户id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "domain_id": "02753903d8994d8ea664166ed6b9cc24",
  "total": 8,
  "unblock_record": [
    {
      "block_id": 37090,
      "blocking_time": 1671069809245,
      "executor": "pianjiangtao",
      "ip": "100.93.15.45",
      "sort_time": 1671070811966,
      "status": "success",
      "unblock_type": "manual",
      "unblocking_time": 1671070811966
    },
    {
      "block_id": 37089,
      "blocking_time": 1671006261093,
      "executor": "System",
      "ip": "100.93.3.136",
      "sort_time": 167100981116,
      "status": "success",
      "unblock_type": "automatic",
      "unblocking_time": 1671009811163
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
