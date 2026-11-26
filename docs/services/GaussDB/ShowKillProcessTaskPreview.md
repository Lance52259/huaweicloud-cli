# ShowKillProcessTaskPreview

预览当前自动Kill会话任务中符合条件的会话。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/process/task/preview`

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
  --instance_id
    required    string    path    **参数解释**：
    
    实例ID，此参数是实例的唯一标识。
    
    获取方法请参见[查询实例列表](https://support.huaweicloud.com/api-taurusdb/ListGaussMySqlInstancesUnifyStatus.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为in07，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --time
    required    string    query    **参数解释**：  
    
    持续时间，单位为秒。持续时间大于等于该值的会话满足Kill条件。
    
    **约束限制**：  
    
    整数。
    
    **取值范围**：  
    
    由数字组成，其中数字表示的范围应为1-2147483647。
    
    **默认取值**：  
    
    不涉及。
  --command
    optional    string    query    **参数解释**：  
    
    命令。  
    
    **约束限制**：  
    
    不涉及。  
    
    **取值范围**：  
    
    不涉及。
    
    **默认取值**：  
    
    不涉及。
  --db
    optional    string    query    **参数解释**：  
    
    数据库名。  
    
    **约束限制**：  
    
    不涉及。 
    
    **取值范围**：  
    
    1到64个字符之间，由字母、数字、中划线或下划线组成，不能包含其他特殊字符。 
    
    **默认取值**：  
    
    不涉及。
  --host
    optional    string    query    **参数解释**：  
    
    主机。  
    
    **约束限制**：  
    
    不涉及。  
    
    **取值范围**：  
    
    不涉及。
    
    **默认取值**：  
    
    不涉及。
  --info
    optional    string    query    **参数解释**：  
    
    SQL语句。  
    
    **约束限制**：  
    
    不涉及。
    
    **取值范围**：  
    
    不涉及。
    
    **默认取值**：  
    
    不涉及。
  --user
    optional    string    query    **参数解释**：
    
    用户名。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    名称在1到32个字符之间，由字母、数字、中划线或下划线组成，不能包含其他特殊字符。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowKillProcessTaskPreview --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowKillProcessTaskPreview --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "command": "value",
    "db": "value",
    "host": "value",
    "info": "value",
    "time": "value",
    "user": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowKillProcessTaskPreview --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "processes": [
    {
      "command": "Query",
      "db": "test",
      "id": 3109401,
      "sql_info": "SELECT sleep(600)\\nLIMIT 0, 50",
      "state": "User sleep",
      "state_duration": 28,
      "user": "root"
    }
  ],
  "total_count": 1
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
