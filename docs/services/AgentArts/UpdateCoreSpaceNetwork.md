# UpdateCoreSpaceNetwork

更新指定Space的网络访问配置。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/core/spaces/{{space_id}}/network`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --space_id
    required    string    path    **参数解释：** 
    记忆库 ID，唯一标识一个记忆库，可以通过AgentArts智能体记忆库控制台或者记忆库查询接口获取。
    **约束限制：**
    仅支持字母、数字和中划线。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --body.private_access_config.enable
    optional    boolean    body    **参数解释：**
    是否开启内网访问。
    **取值范围：**
    - true: 开启内网访问
    - false: 关闭内网访问
  --body.private_access_config.subnet_id
    optional    string    body    **参数解释：**
    租户子网 ID，获取方式：[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
    **取值范围：**
    不涉及。
  --body.private_access_config.vpc_id
    optional    string    body    **参数解释：**
    租户 VPC ID，获取方式：[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)。
    **取值范围：**
    不涉及。
  --body.public_access_enable
    optional    boolean    body    **参数解释：**
    是否开启公网访问。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 开启公网访问
    - false: 关闭公网访问
    **默认取值：**
    false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts UpdateCoreSpaceNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateCoreSpaceNetwork --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "body": {
      "private_access_config": {
        "enable": true,
        "subnet_id": "string",
        "vpc_id": "string"
      },
      "public_access_enable": true
    }
  },
  "path": {
    "space_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts UpdateCoreSpaceNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  public_access_enable
    boolean    **参数解释：**
    是否开启公网访问。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 开启公网访问
    - false: 关闭公网访问
    **默认取值：**
    false
  private_access_config.enable
    boolean    **参数解释：**
    是否开启内网访问。
    **取值范围：**
    - true: 开启内网访问
    - false: 关闭内网访问
  private_access_config.vpc_id
    string    **参数解释：**
    租户 VPC ID，获取方式：[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)。
    **取值范围：**
    不涉及。
  private_access_config.subnet_id
    string    **参数解释：**
    租户子网 ID，获取方式：[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "private_access_config": {
    "enable": true,
    "subnet_id": "string",
    "vpc_id": "string"
  },
  "public_access_enable": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
