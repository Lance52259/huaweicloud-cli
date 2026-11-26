# SwitchGaussMySqlProxyBinlogPull

打开或关闭数据库代理拉取Binlog开关。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/proxy/{{proxy_id}}/binlog-pull`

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
  --proxy_id
    required    string    path    **参数解释**：
    
    数据库代理ID，此参数是代理的唯一标识。
    获取方法请参见[查询数据库代理信息列表](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlProxyList.html)。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    
    只能由英文字母、数字组成，后缀为po01，长度为36个字符。
    
    **默认取值**：
    
    不涉及。
  --support_binlog_pull
    required    boolean    body    **参数解释**：
    
    数据库代理拉取Binlog开关。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - true：开启。
    - false：关闭。
    
    **默认取值**：
    
    不涉及。
  --type
    required    string    body    **参数解释**：
    
    数据库代理模式。
    
    **约束限制**：
    
    不涉及。
    
    **取值范围**：
    - readwrite：读写模式。
    - readonly：TP只读模式。
    
    **默认取值**：
    
    不涉及。
  --binlog_route_master
    optional    boolean    body    **参数解释**：
    数据库代理是否从数据库主节点拉取Binlog。
    
    **约束限制**：
    
    - 读写代理可以设置从数据库主节点或者只读节点拉取Binlog，TP只读代理只支持从只读节点拉取Binlog。
    - binlog_route_master参数仅在support_binlog_pull为true时生效。
    
    **取值范围**：
    - true：从主节点拉取。
    - false：从只读节点拉取。
    
    **默认取值**：
    
    false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDB SwitchGaussMySqlProxyBinlogPull --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB SwitchGaussMySqlProxyBinlogPull --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "binlog_route_master": true,
    "support_binlog_pull": true,
    "type": "readwrite"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "proxy_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDB SwitchGaussMySqlProxyBinlogPull --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "a4217ac4-12cd-4fb3-acfc-db4a4a1896ea"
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
