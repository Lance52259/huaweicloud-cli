# ShowKillProcessHistory

查询Kill会话历史记录。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/process/kill/history`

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
  --end_time
    optional    integer    query    **参数解释**：  
    
    Kill会话的结束时间。  
    
    **约束限制**：  
    
    - 格式为UNIX时间戳，单位是毫秒。
    - end_time要大于start_time。 
    
    **取值范围**：  
    
    不涉及。
    
    **默认取值**：  
    
    不涉及。
  --page_num
    optional    integer    query    **参数解释**：  
    
    当前页数。  
    
    **约束限制**：  
    
    必须为整数，不能为负数。  
    
    **取值范围**：  
    
    ≥0。
    
    **默认取值**：  
    
    1。
  --page_size
    optional    integer    query    **参数解释**：  
    
    每页大小。  
    
    **约束限制**：  
    
    必须为整数，不能为负数。  
    
    **取值范围**：  
    
    1-100。
    
    **默认取值**：  
    
    10。
  --start_time
    optional    integer    query    **参数解释**：
    
    Kill会话的开始时间。
    
    **约束限制**：
    
    - 格式为UNIX时间戳，单位是毫秒。
    - start_time要小于end_time。
    
    **取值范围**：
    
    不涉及。
    
    **默认取值**：
    
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB ShowKillProcessHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowKillProcessHistory --skeleton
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
    "end_time": 1,
    "page_num": 1,
    "page_size": 1,
    "start_time": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB ShowKillProcessHistory --cli-profile=profileName --cli-jsonInput=request.json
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
      "db": "testdb",
      "host": "100.79.0.147:40620",
      "info": "select sleep(600)",
      "instance_id": "acb32c2d96cb476385cc4401ce66f1fdin07",
      "kill_time": "1785814753",
      "mode": "once",
      "node_id": "74c547079422484bbf1a6aba76100cb5no07",
      "session_id": "4175629",
      "state": "User sleep",
      "task_id": "0",
      "time": "15",
      "user": "testuser"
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
