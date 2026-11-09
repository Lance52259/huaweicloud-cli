# AddIpGroupIp

添加IP地址组中的IP网段。
该接口属于异步接口，接口返回后，后台的添加任务仍在执行；可以使用查询IP地址组详情接口查询状态，当IP地址组状态为ACTIVE时，表示条目添加完成。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`POST /v1/ip-groups/{{ip_group_id}}/add-ips`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ip_group_id
    required    string    path    IP地址组ID。
  --ip_list.[N].cidr
    required    string    body    IP地址组中的IP网段，cidr格式。
  --ip_list.[N].description
    optional    string    body    IP地址组中的IP网段描述，取值范围：0~255个字符之间，禁止输入字符：<>。
```

## 请求示例

```bash
hcloud GA AddIpGroupIp --cli-profile=profileName --ip_group_id=value --ip_list.[N].cidr=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
