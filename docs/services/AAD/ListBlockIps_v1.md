# ListBlockIps

查询租户封堵列表

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`GET /v1/unblockservice/{{domain_id}}/block-list`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户id
```

## 请求示例

```bash
hcloud AAD ListBlockIps/v1 --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  blocking_list.[N].ip
    string    ip地址
  blocking_list.[N].blocking_time
    integer    封堵时间
  blocking_list.[N].estimated_unblocking_time
    integer    预计解封时间
  blocking_list.[N].status
    string    状态。unblocking：解封中；success：成功；failed：失败
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "blocking_list": [
    {
      "blocking_time": 1672110604844,
      "estimated_unblocking_time": 1672114204823,
      "ip": "100.93.15.45",
      "status": "blocking"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
