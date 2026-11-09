# ChangeCloudPhoneServerModel

变更云手机服务器规格。接口调用成功后，大约2分钟左右规格会变更结束，在订单中心可以查看到变更的订单状态为成功，且查询服务器的详细信息，可以查看到服务器规格名称已经变成新的规格名称。

- 云服务：CPH（CPH）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cloud-phone/servers/change-server-model`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --phone_model_name
    required    string    body    目标云手机规格。要求与变更前云手机规格路数相同，与目标云手机服务器规格匹配。
  --server_id
    required    string    body    云手机服务器的唯一标识。只有特定的服务器才能操作变更规格。
  --server_model_name
    required    string    body    目标云手机服务器规格，不超过64个字节。仅允许相同代系服务器之间的规格切换。
  --extend_param.is_auto_pay
    optional    integer    body    否自动付款。默认不自动付款。如果是规格升配的变更，则需要支付额外的费用，如果是降配的变更，则会自动退款。
    - 1 ：自动付款
    - 0 ：不自动付款
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CPH ChangeCloudPhoneServerModel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CPH ChangeCloudPhoneServerModel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "extend_param": {
      "is_auto_pay": 1
    },
    "phone_model_name": "rx1.cp.sp.c105.d8.e5v5",
    "server_id": "a176d8625981453bbafbc0a321d8d6a1",
    "server_model_name": "physical.rx1.xlarge.special"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CPH ChangeCloudPhoneServerModel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求的唯一标识ID。
  order_id
    string    订单ID，不超过64个字节。
  product_id
    string    产品ID，不超过64个字节。
  error_msg
    string    任务错误码说明。
  error_code
    string    任务错误码。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "order_id": "CS1710111105S8IPB",
  "product_id": "00301-25217-0--0",
  "request_id": "1564567b8bab40f34711234cb80d8574"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
