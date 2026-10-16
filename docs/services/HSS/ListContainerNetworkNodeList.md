# ListContainerNetworkNodeList

查询容器集群网络的节点列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container-network/{{cluster_id}}/node`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群ID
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
  --query_field
    optional    string    query    查询字段
  --query_value
    optional    string    query    查询字段值
```

## 请求示例

1. 执行 `hcloud HSS ListContainerNetworkNodeList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListContainerNetworkNodeList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "limit": 1,
    "offset": 1,
    "query_field": "value",
    "query_value": "value"
  }
}
```

```bash
hcloud HSS ListContainerNetworkNodeList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  last_update_time
    integer    数据最近同步时间
  data_list.[N].id
    string    节点id
  data_list.[N].name
    string    节点
  data_list.[N].status
    string    状态
  data_list.[N].ip_addr
    string    ip地址
  data_list.[N].ipv6_addr
    string    ipv6地址
  data_list.[N].private_ip_addr
    string    私有ip地址
  data_list.[N].private_ipv6_addr
    string    私有ipv6地址
  data_list.[N].runtime_version
    string    运行时版本
  data_list.[N].os_version
    string    os版本
  data_list.[N].security_group
    string    安全组
  data_list.[N].server_id
    string    服务器id
  data_list.[N].server_type
    string    服务器类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "id": "0255ac100b03",
      "ip_addr": "100.85.118.255",
      "ipv6_addr": "2001:DB8::2AA:FF:C0A8:640A",
      "name": "assets-test-51208",
      "os_version": "Huawei Cloud EulerOS 2.0",
      "private_ip_addr": "192.168.0.59",
      "private_ipv6_addr": "2001:DB8::2AA:FF:C0A8:640A",
      "runtime_version": "containerd",
      "security_group": "assets-test-cce-node-tfzg2",
      "server_id": "7b7b819e-2cee-40ec-a7a1-c5f66d208613",
      "server_type": "ecs",
      "status": "Active"
    }
  ],
  "last_update_time": 1757900763234,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
