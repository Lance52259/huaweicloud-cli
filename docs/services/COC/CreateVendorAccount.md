# CreateVendorAccount

创建云厂商（阿里云、AWS、Azure和HCS等）账号。

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`POST /v1/vendor-account`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --account_id
    required    string    body    **参数解释：**
    供应商的账户ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
  --account_name
    required    string    body    **参数解释：**
    账户名。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
  --ak
    required    string    body    **参数解释：**
    访问密钥id。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
  --sk
    required    string    body    **参数解释：**
    访问密钥密码。
    **约束限制：**
    不涉及。
    **取值范围：**
    字符串，长度0到64个字符。
    **默认取值：**
    不涉及。
  --vendor
    required    string    body    **参数解释：**
    云厂商信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    - RMS： 华为云。
    - AWS：亚马逊。
    - AZURE：微软。
    - ALI：阿里云。
    - VMWARE：VMware。
    - OPENSTACK：openstack云平台。
    - HCS：Huawei Cloud Stack。
    - OTHER：其他云厂商。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud COC CreateVendorAccount --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC CreateVendorAccount --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_id": "string",
    "account_name": "string",
    "ak": "string",
    "sk": "string",
    "vendor": "string"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud COC CreateVendorAccount --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释：**
    CloudCMDB分配的uuid。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "688b32521c083f512c338cf2"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
