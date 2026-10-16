# DeleteNics

删除网卡。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/cloudservers/{{instance_id}}/nics/delete`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    边缘实例ID。
  --nics.[N].id
    required    string    body    网卡ID。
```

## 请求示例

```bash
hcloud IEC DeleteNics --cli-profile=profileName --instance_id=value --nics.[N].id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "d0272146-f6d8-4e3c-a1dc-196ec4a2f848"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
