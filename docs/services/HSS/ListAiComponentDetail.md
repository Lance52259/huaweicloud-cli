# ListAiComponentDetail

查询AI组件详细信息

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/ai-component/detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalogue
    required    string    query    **参数解释**:
    AI组件类别
    **约束限制**:
    不涉及
    **取值范围**:
    - app：应用
    - tool：工具
    - service：服务
    
    **默认取值**:
    不涉及
  --category
    required    string    query    **参数解释**:
    资产类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机资产
    - container：容器资产
    - serverless：Serverless安全场景
    
    **默认取值**:
    host
  --ai_application
    optional    string    query    **参数解释**:
    AI应用名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --ai_tool
    optional    string    query    **参数解释**:
    AI工具名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --container_id
    optional    string    query    **参数解释**:
    容器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --container_name
    optional    string    query    **参数解释**:
    容器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --first_scan_time
    optional    integer    query    **参数解释**:
    首次扫描时间，时间单位毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    取值0-9223372036854775807
    **默认取值**:
    不涉及
  --host_id
    optional    string    query    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --installation_path
    optional    string    query    **参数解释**:
    安装路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-512位
    **默认取值**:
    不涉及
  --latest_scan_time
    optional    integer    query    **参数解释**:
    最近扫描时间，时间单位毫秒（ms）
    **约束限制**:
    不涉及
    **取值范围**:
    取值0-9223372036854775807
    **默认取值**:
    不涉及
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --server_ip
    optional    string    query    **参数解释**:
    category==host时 表示服务器IP地址
    category==container时 表示节点IP地址
    category==serverless时 表示实例IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --server_name
    optional    string    query    **参数解释**:
    category==host时 表示服务器名称
    category==container时 表示节点名称
    category==serverless时 表示实例名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --type
    optional    string    query    **参数解释**:
    AI应用类型
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64位
    **默认取值**:
    不涉及
  --version
    optional    string    query    **参数解释**:
    AI版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-32位
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListAiComponentDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListAiComponentDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ai_application": "value",
    "ai_tool": "value",
    "catalogue": "value",
    "category": "value",
    "container_id": "value",
    "container_name": "value",
    "first_scan_time": 1,
    "host_id": "value",
    "image_name": "value",
    "installation_path": "value",
    "latest_scan_time": 1,
    "limit": 1,
    "offset": 1,
    "server_ip": "value",
    "server_name": "value",
    "type": "value",
    "version": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListAiComponentDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**：
    AI组件详情列表总数
  data_list.[N].server_name
    string    **参数解释**：
    category==host时 表示服务器名称
    category==container时 表示节点名称
    category==serverless时 表示实例名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].server_ip
    string    **参数解释**：
    category==host时 表示服务器IP地址
    category==container时 表示节点IP地址
    category==serverless时 表示实例IP地址       
    **取值范围**：
    字符长度1-128位
  data_list.[N].ai_application
    string    **参数解释**：
    AI应用名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].ai_tool
    string    **参数解释**：
    AI工具名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].type
    string    **参数解释**：
    AI应用类型
    **取值范围**：
    字符长度1-256位
  data_list.[N].version
    string    **参数解释**：
    版本号
    **取值范围**：
    字符长度1-64位
  data_list.[N].startup_path
    string    **参数解释**：
    应用启动路径
    **取值范围**：
    字符长度1-512位
  data_list.[N].startup_time
    integer    **参数解释**：
    应用启动时间
    **取值范围**：
    时间戳，毫秒级
  data_list.[N].install_path
    string    **参数解释**：
    安装路径
    **取值范围**：
    字符长度1-512位
  data_list.[N].cmdline
    string    **参数解释**：
    应用启动命令行
    **取值范围**：
    字符长度1-512位
  data_list.[N].first_scan_time
    integer    **参数解释**：
    首次扫描时间
    **取值范围**：
    时间戳，毫秒级
  data_list.[N].latest_scan_time
    integer    **参数解释**：
    最近一次扫描时间
    **取值范围**：
    时间戳，毫秒级
  data_list.[N].container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    字符长度1-128位
  data_list.[N].host_id
    string    **参数解释**：
    服务器ID，查看服务器详情使用
    **取值范围**：
    字符长度1-128位
  data_list.[N].pid
    integer    **参数解释**：
    应用进程PID
    **取值范围**：
    取值0-2147483647
  data_list.[N].ppid
    integer    **参数解释**：
    应用进程的父进程PID
    **取值范围**：
    取值0-2147483647
  data_list.[N].user
    string    **参数解释**：
    应用运行用户
    **取值范围**：
    字符长度1-128位
  data_list.[N].net_info.[N].listen_ip
    string    **参数解释**：
    应用进程监听IP
    **取值范围**：
    取值0-2147483647
  data_list.[N].net_info.[N].listen_protocol
    string    **参数解释**：
    应用进程监听对应的网络协议
    **取值范围**：
    - tcp：tcp协议
    - udp：udp协议
  data_list.[N].net_info.[N].listen_port
    integer    **参数解释**：
    应用进程监听端口
    **取值范围**：
    取值0-2147483647
  data_list.[N].net_info.[N].listen_status
    string    **参数解释**：
    应用进程监听状态
    **取值范围**：
    - established：已建立连接
    - closed：连接已关闭
    - listening：监听中
    - other：连接中间态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "server_name": "ecs_test"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
