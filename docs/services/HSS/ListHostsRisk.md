# ListHostsRisk

ECS风险状况。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/host-management/hosts-risk`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id_list
    required    array<string>    query    主机ID列表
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
```

## 请求示例

1. 执行 `hcloud HSS ListHostsRisk --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListHostsRisk --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_id_list": [
      "value1"
    ]
  }
}
```

```bash
hcloud HSS ListHostsRisk --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].host_id
    string    服务器ID
  data_list.[N].agent_status
    string    Agent状态，包含如下5种。
      - not_installed ：未安装。
      - online ：在线。
      - offline ：离线。
      - install_failed ：安装失败。
      - installing ：安装中。
  data_list.[N].install_result_code
    string    安装结果，包含如下12种。
      - install_succeed ：安装成功。
      - network_access_timeout ：网络不通，访问超时。
      - invalid_port ：无效端口。
      - auth_failed ：认证错误，口令不正确。
      - permission_denied ：权限错误，被拒绝。
      - no_available_vpc ：没有相同VPC的agent在线虚拟机。
      - install_exception ：安装异常。
      - invalid_param ：参数错误。
      - install_failed ：安装失败。
      - package_unavailable ：安装包失效。
      - os_type_not_support ：系统类型错误。
      - os_arch_not_support ：架构类型错误。
  data_list.[N].version
    string    主机开通的版本，包含如下7种输入。
      - hss.version.null ：无。
      - hss.version.basic ：基础版。
      - hss.version.advanced ：专业版。
      - hss.version.enterprise ：企业版。
      - hss.version.premium ：旗舰版。
      - hss.version.wtp ：网页防篡改版。
      - hss.version.container.enterprise ：容器版。
  data_list.[N].protect_status
    string    防护状态，包含如下2种。
    - closed ：未防护。
    - opened ：防护中。
  data_list.[N].detect_result
    string    云主机安全检测结果，包含如下4种。
    - undetected ：未检测。
    - clean ：无风险。
    - risk ：有风险。
    - scanning ：检测中。
  data_list.[N].asset
    integer    资产风险
  data_list.[N].vulnerability
    integer    漏洞风险
  data_list.[N].baseline
    integer    基线风险
  data_list.[N].intrusion
    integer    入侵风险
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_status": "online",
      "asset": 11,
      "baseline": 11,
      "detect_result": "clean",
      "host_id": "xxx",
      "install_result_code": "install_succeed",
      "intrusion": 11,
      "protect_status": "opened",
      "version": "hss.version.basic",
      "vulnerability": 11
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
