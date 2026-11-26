# ListConfigurationsDifferences

比较两个参数模板之间的差异。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/configurations/comparison`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --source_configuration_id
    required    string    body    需要进行比较的源参数模板ID。
    
    通过调用[查询参数模板](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlConfigurations.html)接口获取。
    
    请求响应成功后在响应消息体中包含的“id”的值即为source_configuration_id值。
  --target_configuration_id
    required    string    body    需要进行比较的目标参数模板ID。
    
    通过调用[查询参数模板](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlConfigurations.html)接口获取。
    
    请求响应成功后在响应消息体中包含的“id”的值即为target_configuration_id值。
```

## 请求示例

```bash
hcloud GaussDB ListConfigurationsDifferences --cli-profile=profileName --project_id=value --source_configuration_id=value --target_configuration_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "differences": [
    {
      "parameter_name": "innodb_purge_threads",
      "source_value": 1,
      "target_value": 4
    },
    {
      "parameter_name": "connect_timeout",
      "source_value": 10,
      "target_value": 20
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
