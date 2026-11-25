# ListProcesses

查询主机或容器上的进程列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/processes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    query    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --category
    optional    string    query    **参数解释**:
    类别
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机
    - container：容器
    - serverless：无服务器
    
    **默认取值**:
    host
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --host_ip
    optional    string    query    **参数解释**:
    服务器IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --launch_params
    optional    string    query    **参数解释**:
    进程启动参数
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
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
  --path
    optional    string    query    **参数解释**:
    进程可执行文件路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    不涉及
  --user
    optional    string    query    **参数解释**:
    进程启动用户
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListProcesses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListProcesses --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "category": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "launch_params": "value",
    "limit": 1,
    "offset": 1,
    "path": "value",
    "user": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListProcesses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_ip
    string    **参数解释**:
    服务器IP
    **取值范围**:
    字符长度1-128位
  data_list.[N].process_path
    string    **参数解释**：
    进程路径
    **取值范围**：
    字符长度1-256位
  data_list.[N].launch_params
    string    **参数解释**
    进程启动参数
    **取值范围**
    字符长度1-256位
  data_list.[N].launch_time
    integer    **参数解释**:
    进程启动时间
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].user_name
    string    **参数解释**:
    用户名
    **取值范围**:
    字符长度1-64位
  data_list.[N].run_permission
    string    **参数解释**
    运行权限，对应mode
    **取值范围**
    字符长度1-256位
  data_list.[N].process_pid
    integer    **参数解释**：
    进程ID
    **取值范围**：
    最小值0，最大值2147483647
  data_list.[N].parent_process_pid
    integer    **参数解释**:
    父进程id
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].parent_process_name
    string    **参数解释**
    父进程名称
    **取值范围**
    字符长度1-256位
  data_list.[N].hash
    string    **参数解释**
    文件hash
    **取值范围**
    字符长度1-256位
  data_list.[N].container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].container_name
    string    **参数解释**：
    容器实例名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].pod_id
    string    **参数解释**
    Pod ID
    **取值范围**
    字符长度1-128位
  data_list.[N].pod_name
    string    **参数解释**
    Pod名称
    **取值范围**
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "eb5d03f02fffd85aaf5d0ba5c992d97713244f420e0b076dcf6ae0574c78aa4b",
      "container_id": "ce794b8a6071f5fd7e4d142dab7b36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "hash": "f4a7c1e93b5d82a6f0c4e1d3b7a925801cf64e2d93a1b5c7e8f02d4a6b8c0e13",
      "host_id": "dd91cd32-a238-4c0e-bc01-3b11653714ac",
      "host_ip": "192.168.0.1",
      "host_name": "ecs-euler-z00800211",
      "launch_params": "--config=/etc/hss/agent.conf",
      "launch_time": 1673504622000,
      "parent_process_name": "systemd",
      "parent_process_pid": 1,
      "pod_id": "f94a8937-0380-47b8-9425-24bce282941d",
      "pod_name": "image-sync-job-test",
      "process_path": "/CloudResetPwdUpdateAgent/bin/wrapper",
      "process_pid": 888,
      "run_permission": "rwx------",
      "user_name": "root"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
