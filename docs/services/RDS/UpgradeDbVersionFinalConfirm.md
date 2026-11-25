# UpgradeDbVersionFinalConfirm

数据库小版本升级后最后确认操作

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/db-upgrade/operation`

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
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**:
    
    不涉及。
    
    **默认取值**:
    
    不涉及。
  --action
    required    string    body    **参数解释**
    
    要进行的操作。confirm表示确认完成升级，rollback表示要回滚至原始版本
    
    **取值范围**
    
    confirm,rollback
    
    **约束限制**
    
    不涉及
    
    **默认取值**
    
    不涉及
  --force_rollback
    optional    boolean    body    **参数解释**
    
    回滚时是否强制回滚
    
    **取值范围**
    
    true,false
    
    **约束限制**
    
    不涉及
    
    **默认取值**
    
    false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RDS UpgradeDbVersionFinalConfirm --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS UpgradeDbVersionFinalConfirm --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "value",
    "force_rollback": true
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
hcloud RDS UpgradeDbVersionFinalConfirm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "b3ae1078-fc1d-40b4-86a4-a01726fcba80"
}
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
