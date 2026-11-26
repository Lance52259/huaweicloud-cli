# ModifyAutoExpandPolicy

修改存储空间自动扩容策略。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/storage/auto-expand-policy`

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
    
    **默认值**：
    
    en-us。
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --switch_option
    required    boolean    body    **参数解释**：
    
    自动扩容策略开关。
    
    **取值范围**：
    
    - true：表示开启。
    - false：表示关闭。
  --limit_size
    optional    integer    body    **参数解释**：
    
    存储自动扩容上限，需要为10的倍数，单位GB。
    
    **取值范围**：
    
    10 - 最大容量上限。
    
    示例：500
  --step_percent
    optional    integer    body    **参数解释**：
    
    扩容步长百分比。
    
    **取值范围**: 
    
    5 - 50
  --trigger_available_percent
    optional    integer    body    **参数解释**：
    
    可用存储空间率。
    
    **取值范围**：
    
    - 10
    - 15
    - 20
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ModifyAutoExpandPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ModifyAutoExpandPolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "limit_size": 1,
    "step_percent": 1,
    "switch_option": true,
    "trigger_available_percent": 1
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
hcloud GaussDB ModifyAutoExpandPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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
