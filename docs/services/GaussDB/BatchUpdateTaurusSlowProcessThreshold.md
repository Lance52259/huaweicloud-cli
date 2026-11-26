# BatchUpdateTaurusSlowProcessThreshold

批量修改实例慢会话阈值。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/slow-process-threshold`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**：
    
    请求语言类型。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    - en-us：英文。
    - zh-cn：中文。
    
    **默认取值**：
    
    en-us。
  --instance_ids.[N]
    required    array<string>    body    **参数解释**：
    
    批量修改慢会话阈值的实例ID列表。实例ID只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    列表不能为空，且列表长度小于等于100。
  --slow_process_threshold
    required    integer    body    **参数解释**：
    
    实例慢会话阈值。单位为秒。
    
    **约束限制**： 
    
    不涉及。
    
    **取值范围**：
    
    1-86400。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB BatchUpdateTaurusSlowProcessThreshold --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB BatchUpdateTaurusSlowProcessThreshold --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "slow_process_threshold": 1
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB BatchUpdateTaurusSlowProcessThreshold --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.00114000",
  "error_msg": "系统内部错误"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.00114000",
  "error_msg": "系统内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
