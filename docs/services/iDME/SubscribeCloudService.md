# SubscribeCloudService

本接口用于开通工业数字模型驱动引擎（Industrial Digital Model Engine，简称iDME）实例。

- 云服务：iDME（iDME）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/{{service_type}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_type
    required    string    path    iDME服务的类型。
    
    说明：目前仅支持接口开通设计态服务STUDIO
    
    示例：STUDIO
```

## 请求示例

```bash
hcloud iDME SubscribeCloudService --cli-profile=profileName --project_id=value --service_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    响应状态码
  message
    string    响应信息
  order_ids.[N]
    array<string>    包年/包月订单ID,按需场景为空。
  job_ids.[N]
    array<string>    jobIds,包年/包月场景为空。
  job_id
    string    jobId,包年/包月场景为空。
  product_name
    string    产品名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 200,
  "job_id": "",
  "job_ids": null,
  "message": "",
  "order_ids": null,
  "product_name": ""
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
