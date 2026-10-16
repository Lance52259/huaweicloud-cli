# ShowConsoleConfig

查询局点支持特性。

- 云服务：CCM（CCM）
- 接口版本：v1
- 请求方式：`GET /v1/pca/config/console`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud CCM ShowConsoleConfig --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_support_eps
    boolean    是否支持企业项目。
  is_support_sm2
    boolean    是否支持SM2算法。
  is_support_dhsm
    boolean    是否支持专属加密集群。
  dhsm_regions.[N]
    array<string>    专属加密集群支持的region列表。
  is_support_yearly_monthly_ca
    boolean    是否支持包年包月CA。
  is_support_iam5
    boolean    是否支持IAM5鉴权。
  is_support_ocsp
    boolean    是否支持OCSP查询。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agency_granted": "true"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
