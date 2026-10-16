# ListCommonHost

查询服务器列表-公共接口

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/common/hosts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --agent_status
    optional    string    query    **参数解释**：
    Agent状态
    **约束限制**:
    不涉及
    **取值范围**：
    - installed：已安装
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
    
    **默认取值**:
    不涉及
  --asset_value
    optional    string    query    **参数解释**:
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
    
    **默认取值**:
    不涉及
  --cluster_id
    optional    string    query    **参数解释**:
    集群ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --cluster_name
    optional    string    query    **参数解释**:
    集群名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256位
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
  --feature_name
    optional    string    query    **参数解释**:
    策略名称
    **约束限制**:
    不涉及
    **取值范围**:
    **取值范围**:
    - av_detect_feature：AV策略
    
    **默认取值**:
    无
  --group_id
    optional    string    query    **参数解释**:
    服务器组的唯一标识ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --host_id
    optional    string    query    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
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
  --private_ip
    optional    string    query    **参数解释**:
    服务器私有IP
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --public_ip
    optional    string    query    **参数解释**:
    服务器弹性IP地址
    **约束限制**:
    不涉及
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
    **默认取值**:
    无
  --version_name_lower
    optional    string    query    **参数解释**：
    主机开通的版本,低于该版本
    **约束限制**:
    不涉及
    **取值范围**：
    - hss.version.basic：基础版。
    - hss.version.advanced：专业版。
    - hss.version.enterprise：企业版。
    - hss.version.premium：旗舰版。
    - hss.version.wtp：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    
    **默认取值**:
    不涉及
  --version_name_upper
    optional    string    query    **参数解释**：
    主机开通的版本,高于该版本
    **约束限制**:
    不涉及
    **取值范围**：
    - hss.version.basic：基础版。
    - hss.version.advanced：专业版。
    - hss.version.enterprise：企业版。
    - hss.version.premium：旗舰版。
    - hss.version.wtp：网页防篡改版。
    - hss.version.container.enterprise：容器版。
    
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListCommonHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListCommonHost --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "agent_status": "value",
    "asset_value": "value",
    "cluster_id": "value",
    "cluster_name": "value",
    "enterprise_project_id": "value",
    "feature_name": "value",
    "group_id": "value",
    "host_id": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "version_name_lower": "value",
    "version_name_upper": "value"
  }
}
```

```bash
hcloud HSS ListCommonHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    总数
    **取值范围**:
    最小值0，最大值2147483647
  data_list.[N].host_id
    string    **参数解释**:
    服务器的唯一标识ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].public_ip
    string    **参数解释**:
    服务器弹性IP地址
    **取值范围**:
    IPv4格式（长度7-15位）、IPv6格式（长度15-39位）
  data_list.[N].private_ip
    string    **参数解释**:
    服务器私有IP
    **取值范围**:
    字符长度1-128位
  data_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **取值范围**:
    字符长度1-64位
  data_list.[N].os_type
    string    **参数解释**：
    操作系统类型
    **取值范围**：
    - Linux：Linux
    - Windows：Windows
  data_list.[N].host_status
    string    **参数解释**：
    服务器状态
    **取值范围**：
    - ACTIVE：运行中
    - SHUTOFF：关机
    - BUILDING：创建中
    - ERROR：故障
  data_list.[N].agent_status
    string    **参数解释**：
    Agent状态
    **取值范围**：
    - installed：已安装
    - not_installed：未安装
    - online：在线
    - offline：离线
    - install_failed：安装失败
    - installing：安装中
  data_list.[N].os_name
    string    **参数解释**:
    操作系统名称
    **取值范围**:
    字符长度1-64位
  data_list.[N].os_version
    string    **参数解释**:
    操作系统版本
    **取值范围**:
    字符长度1-64位
  data_list.[N].asset_value
    string    **参数解释**:
    资产重要性
    **约束限制**:
    不涉及
    **取值范围**：
    - important：重要资产
    - common：一般资产
    - test：测试资产
    
    **默认取值**:
    不涉及
  data_list.[N].cluster_id
    string    **参数解释**:
    集群ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].cluster_name
    string    **参数解释**:
    集群名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].group_id
    string    **参数解释**:
    服务器组ID
    **取值范围**:
    字符范围1-64位
  data_list.[N].group_name
    string    **参数解释**:
    集群名称
    **取值范围**:
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "b3a68e22d489e46d7b4d3fc0706b8e196cfb337cf2a440e1baa6d49c5e321de3",
      "host_id": "c99059b9-a0c1-4314-ad0b-b0b23e173ca2",
      "host_name": "host-10-0-0-116",
      "os_type": "Linux",
      "private_ip": "10.0.0.116,172.17.0.1",
      "public_ip": "100.84.113.111"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
