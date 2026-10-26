# SetBackupRetainPolicy

设置备份保留策略

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/backup-retain-policy`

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
    
    - en-us
    - zh-cn
    **默认取值**：
    
    en-us。
  --auto
    required    string    body    **参数解释**
    
    自动备份保留策略。NONE不保留，LAST保留最后一个，ALL全部保留。
    
    **约束限制**
    
    不涉及
    
    **取值范围**
    
    NONE、LAST、ALL
    
    **默认取值**
    
    不涉及。
  --instanceids.[N]
    required    array<string>    body    **参数解释**
    
    实例ID列表，实例ID是实例的唯一标识。
    
    **约束限制**
    
    不涉及。
    
    **取值范围**
    
    实例ID只能由英文字母、数字组成，长度为36个字符。
    
    **默认取值**
    
    不涉及。
  --manual
    required    string    body    **参数解释**
    
    手动备份保留策略。NONE不保留，LAST保留最后一个，ALL全部保留。
    
    **约束限制**
    
    不涉及
    
    **取值范围**
    
    NONE、LAST、ALL
    
    **默认取值**
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS SetBackupRetainPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS SetBackupRetainPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "auto": "value",
    "instanceids": [
      {}
    ],
    "manual": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RDS SetBackupRetainPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\"successful\"}"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
