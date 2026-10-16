# CheckPutEvents

发布事件到事件源成功需要有订阅等条件，预先校验。

- 云服务：EG（EG）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/events/check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sources.[N].channel_id
    optional    string    body    事件通道ID
  --sources.[N].source_name
    optional    string    body    事件源名称
```

## 请求示例

```bash
hcloud EG CheckPutEvents --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  failed_count
    integer    预校验发布事件失败的个数
  sources.[N].channel_id
    string    事件通道id
  sources.[N].source_name
    string    事件源名称
  sources.[N].check_result
    boolean    发送事件是否成功检查结果
  sources.[N].check_detail
    string    发送事件是否成功检查明细
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failed_count": 0,
  "sources": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
