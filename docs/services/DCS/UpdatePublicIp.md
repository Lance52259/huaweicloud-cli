# UpdatePublicIp

开启/修改实例公网访问。

- 云服务：DCS（DCS）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/instances/{{instance_id}}/public-ip`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID。
  --elb_id
    optional    string    body    公网访问绑定的ELB ID，当Redis版本为4.0，5.0，6.0和企业版时，该参数为必填参数。
  --enable_ssl
    optional    boolean    body    是否开启SSL，仅在开启SSL时有值，当Redis版本为3.0时，该参数为必填参数。
  --publicip_id
    optional    string    body    公网访问绑定的ELB的EIP的ID，当Redis版本为3.0时，该参数为必填参数。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DCS UpdatePublicIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DCS UpdatePublicIp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "elb_id": "3ee8da68-5a23-4ca4-b5e0-74ff996e16be",
    "enable_ssl": true,
    "publicip_id": "00130845-97c3-43fa-88eb-85cfb08d87ca"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DCS UpdatePublicIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    请求提交任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "ff808081816ba43101816ba4e0ea0000"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DCS.4063",
  "error_msg": "Invalid {0} parameter in the request."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
