# ListWebTamperEvent

查询网页防篡改事件列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/webtamper/events`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    **参数解释**:
    网页防篡改类型
    **约束限制**:
    不涉及。
    **取值范围**:
    - container_wtp：容器网页防篡改
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    **参数解释**：
    集群id
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
    不涉及
  --cluster_name
    optional    string    query    **参数解释**:
    所属集群名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --container_id
    optional    string    query    **参数解释**:
    受影响容器id
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --container_name
    optional    string    query    **参数解释**:
    容器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --end_event_time
    optional    integer    query    **参数解释**:
    开始时间，13位时间戳
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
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
  --file_path
    optional    string    query    **参数解释**:
    防护文件的文件路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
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
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
  --host_private_ip
    optional    string    query    **参数解释**:
    主机私有IP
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
    字符长度1-512位
    **默认取值**:
    不涉及
  --image_version
    optional    string    query    **参数解释**:
    镜像版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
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
  --process_env
    optional    string    query    **参数解释**:
    进程环境，是指在容器内的进程或者宿主机的进程
    **约束限制**:
    不涉及
    **取值范围**:
    - host：主机进程
    - container：容器进程
    **默认取值**:
    不涉及
  --process_path
    optional    string    query    **参数解释**:
    进程路径
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-256位
    **默认取值**:
    不涉及
  --start_event_time
    optional    integer    query    **参数解释**:
    开始时间，13位时间戳
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值9223372036854775807
    **默认取值**:
    不涉及
  --web_app_name
    optional    string    query    **参数解释**:
    网站应用名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-128位
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListWebTamperEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebTamperEvent --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "cluster_name": "value",
    "container_id": "value",
    "container_name": "value",
    "end_event_time": 1,
    "enterprise_project_id": "value",
    "file_path": "value",
    "host_id": "value",
    "host_name": "value",
    "host_private_ip": "value",
    "image_name": "value",
    "image_version": "value",
    "limit": 1,
    "offset": 1,
    "process_env": "value",
    "process_path": "value",
    "start_event_time": 1,
    "type": "value",
    "web_app_name": "value"
  }
}
```

```bash
hcloud HSS ListWebTamperEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    网页防篡改事件总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].file_path
    string    **参数解释**:
    防护文件
    **取值范围**:
    字符长度0-256位
  data_list.[N].event_description
    string    **参数解释**:
    事件描述
    **取值范围**:
    字符长度0-512位
  data_list.[N].process_path
    string    **参数解释**:
    进程路径
    **取值范围**:
    字符长度0-256位
  data_list.[N].process_cmd
    string    **参数解释**:
    进程命令行
    **取值范围**:
    字符长度0-256位
  data_list.[N].process_pid
    integer    **参数解释**:
    进程pid
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].process_env
    string    **参数解释**:
    进程环境，是指在容器内的进程或者宿主机的进程
    **取值范围**:
    字符长度0-32位
  data_list.[N].web_app_name
    string    **参数解释**:
    网站应用名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].event_time
    integer    **参数解释**:
    检测时间(ms)
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].host_info.host_id
    string    **参数解释**:
    主机id
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_info.host_name
    string    **参数解释**:
    主机名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].host_info.public_ip
    string    **参数解释**:
    主机公网ip
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_info.private_ip
    string    **参数解释**:
    主机私网ip
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_info.asset_value
    string    **参数解释**:
    主机的资产重要性
    **取值范围**:
    - important：重要资产
    - common：一般资产
    - test：测试资产
  data_list.[N].host_info.os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    包含如下2种。
      - Linux ：Linux。
      - Windows ：Windows。
  data_list.[N].host_info.os_name
    string    **参数解释**:
    系统名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].host_info.host_status
    string    **参数解释**:
    服务器状态
    **取值范围**:
    包含如下4种。
    - ACTIVE ：运行中。
    - SHUTOFF ：关机。
    - BUILDING ：创建中。
    - ERROR ：故障。
  data_list.[N].host_info.agent_status
    string    **参数解释**:
    Agent状态
    **取值范围**:
    包含如下6种。
    - installed ：已安装。
    - not_installed ：未安装。
    - online ：在线。
    - offline ：离线。
    - install_failed ：安装失败。
    - installing ：安装中。
  data_list.[N].container_info.image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_info.image_version
    string    **参数解释**：
    镜像版本
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_info.container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_info.container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_info.pod_name
    string    **参数解释**：
    pod name
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_info.pod_ip
    string    **参数解释**：
    pod ip
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_info.namespace
    string    **参数解释**：
    命名空间
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_info.cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    字符长度1-128位
  data_list.[N].container_info.cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "container_info": {
        "cluster_id": "4fe31ffc-330d-11f1-a771-fa163e5eb651",
        "cluster_name": "集群名称",
        "container_id": "4fe31ffc-330d-11f1-a771-fa163e5eb651",
        "container_name": "容器名称",
        "image_name": "镜像名称",
        "image_version": "2.1",
        "namespace": "test",
        "pod_ip": "127.0.0.1",
        "pod_name": "test"
      },
      "event_description": "",
      "event_time": 1760946685000,
      "file_path": "",
      "host_info": {
        "agent_status": "installed",
        "asset_value": "important",
        "host_id": "4fe31ffc-330d-11f1-a771-fa163e5eb651",
        "host_name": "主机名称",
        "host_status": "ACTIVE",
        "os_name": "",
        "os_type": "Windows",
        "private_ip": "127.0.0.1",
        "public_ip": "127.0.0.1"
      },
      "process_cmd": "",
      "process_env": "",
      "process_path": "",
      "process_pid": 12121,
      "web_app_name": ""
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
