# ListWebTamperProtectionContainer

查询防护配置关联的容器信息列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/webtamper/protection-containers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --protection_config_id
    required    string    query    **参数解释**:
    防护配置id
    **约束限制**:
    不涉及。
    **取值范围**:
    字符长度1-64位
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
  --status
    optional    string    query    **参数解释**:
    防护状态
    **约束限制**:
    不涉及
    **取值范围**:
    - protected：防护中
    - partial_protected：部分防护
    - protect_failed：防护失败
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListWebTamperProtectionContainer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebTamperProtectionContainer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "container_id": "value",
    "container_name": "value",
    "enterprise_project_id": "value",
    "host_id": "value",
    "host_name": "value",
    "host_private_ip": "value",
    "limit": 1,
    "offset": 1,
    "protection_config_id": "value",
    "status": "value"
  }
}
```

```bash
hcloud HSS ListWebTamperProtectionContainer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    防护配置关联的容器信息总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].status
    string    description: |
      **参数解释**:
      防护状态
      **取值范围**:
      - protected：防护中
      - partial_protected：部分防护
      - protect_failed：防护失败
  data_list.[N].container_id
    string    **参数解释**：
    容器ID
    **取值范围**：
    字符长度1-256位
  data_list.[N].container_name
    string    **参数解释**：
    容器名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].image_name
    string    **参数解释**：
    镜像名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].image_version
    string    **参数解释**：
    镜像版本
    **取值范围**：
    字符长度1-256位
  data_list.[N].pod_name
    string    **参数解释**：
    pod name
    **取值范围**：
    字符长度1-256位
  data_list.[N].pod_ip
    string    **参数解释**：
    pod ip
    **取值范围**：
    字符长度1-256位
  data_list.[N].namespace
    string    **参数解释**：
    命名空间
    **取值范围**：
    字符长度1-256位
  data_list.[N].all_directory_nums
    integer    **参数解释**:
    防护总目录数量
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].protected_directory_nums
    integer    **参数解释**:
    防护成功数量
    **取值范围**:
    最小值0，最大值2147483647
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
  data_list.[N].cluster_info.cluster_id
    string    **参数解释**：
    集群ID
    **取值范围**：
    字符长度1-128位
  data_list.[N].cluster_info.cluster_name
    string    **参数解释**：
    集群名称
    **取值范围**：
    字符长度1-256位
  data_list.[N].cluster_info.cluster_type
    string    **参数解释**：
    集群类型
    **取值范围**：
    字符长度1-128位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "all_directory_nums": 1,
      "cluster_info": {
        "cluster_id": "1111",
        "cluster_name": "test_cluster",
        "cluster_type": "cce"
      },
      "container_id": "test_contain",
      "container_name": "aa",
      "host_info": {
        "agent_status": "installing",
        "asset_value": "important",
        "host_id": "111",
        "host_name": "test_host",
        "host_status": "ACTIVE",
        "os_name": "",
        "os_type": "Linux",
        "private_ip": "111",
        "public_ip": "111"
      },
      "image_name": "aa",
      "image_version": "1.0",
      "namespace": "name",
      "pod_ip": "11",
      "pod_name": "11",
      "protected_directory_nums": 1,
      "status": "protected"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
