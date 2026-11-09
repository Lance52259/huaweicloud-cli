# CreateV2Agency

创建服务委托，将指定权限策略授权给AI DataLake服务。用户可通过传入支持的委托权限策略，选择性地授予相应权限。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/agencies`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --policy_names.[N]
    required    array<string>    body    **参数解释**：权限策略列表，指定需要授权给AI DataLake服务的权限策略，取值包括：
      - AI_DATALAKE_COMMON_POLICY：基础服务权限策略。
      - AI_DATALAKE_SELF_POLICY：AIDataLake服务自身访问权限策略，用于服务内部资源访问。
      - AI_DATALAKE_LAKEFORMATION_POLICY：LakeFormation功能相关权限策略。
      - AI_DATALAKE_LTS_POLICY：日志功能相关权限策略。
      - AI_DATALAKE_SMN_POLICY：消息通知功能相关权限策略，用来将系统通知消息转发到SMN。
      - AI_DATALAKE_AOM_POLICY：AOM功能相关权限策略。
      - AI_DATALAKE_SWR_POLICY：镜像包注册功能相关权限策略。
      - AI_DATALAKE_VPCEP_POLICY：网络打通功能相关权限策略。
      - AI_DATALAKE_DNS_POLICY：DNS相关权限策略。
      - AI_DATALAKE_OBS_POLICY：OBS相关权限策略。
      - AI_DATALAKE_VPC_POLICY：VPC相关权限策略。
      - AI_DATALAKE_DCS_POLICY：DCS相关权限策略。
      - AI_DATALAKE_DEW_POLICY：DEW相关权限策略。
    **约束限制**：创建委托时，必须包含以下四个必需策略：
      - AI_DATALAKE_COMMON_POLICY：基础服务权限策略。
      - AI_DATALAKE_SELF_POLICY：AIDataLake服务自身访问权限策略，用于服务内部资源访问。
      - AI_DATALAKE_LAKEFORMATION_POLICY：LakeFormation功能相关权限策略。
      - AI_DATALAKE_LTS_POLICY：日志功能相关权限策略。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2Agency --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2Agency --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "policy_names": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2Agency --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agency_name
    string    **参数解释**：委托名称。
    **取值范围**：长度1~128个字符，只能由英文字母、数字及下划线组成。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_name": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00010009",
  "error_msg": "No resources found.",
  "solution_msg": "Ensure the requested resource exists and the parameters are correct."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
