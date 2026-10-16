# ListBlockedIp

查询已拦截IP列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/event/blocked-ip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --host_name
    optional    string    query    服务器名称
  --intercept_status
    optional    string    query    **参数解释**：
    拦截状态
    **约束限制**:
    不涉及
    **取值范围**:
    - intercepted：已拦截。
    - canceled：已解除拦截。
    - cancelling：待解除拦截。
    
    **默认取值**:
    不涉及
  --last_days
    optional    integer    query    查询时间范围天数，与自定义查询时间begin_time，end_time互斥
  --limit
    optional    integer    query    每页显示个数
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
  --src_ip
    optional    string    query    攻击源IP
```

## 请求示例

1. 执行 `hcloud HSS ListBlockedIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListBlockedIp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "host_name": "value",
    "intercept_status": "value",
    "last_days": 1,
    "limit": 1,
    "offset": 1,
    "src_ip": "value"
  }
}
```

```bash
hcloud HSS ListBlockedIp --cli-profile=profileName --cli-jsonInput=request.json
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
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].src_ip
    string    攻击源IP
  data_list.[N].login_type
    string    **参数解释**：
    登录类型
    **约束限制**:
    不涉及
    **取值范围**:
    - mysql：mysql服务。
    - rdp：rdp服务。
    - ssh：ssh服务。
    - vsftp：vsftp服务。
    
    **默认取值**:
    不涉及
  data_list.[N].intercept_num
    integer    拦截次数
  data_list.[N].intercept_status
    string    **参数解释**：
    拦截状态
    **约束限制**:
    不涉及
    **取值范围**:
    - intercepted：已拦截。
    - canceled：已解除拦截。
    - cancelling：待解除拦截。
    
    **默认取值**:
    不涉及
  data_list.[N].block_time
    integer    开始拦截时间，毫秒
  data_list.[N].latest_time
    integer    最近拦截时间，毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "block_time": 1698715135407,
      "host_id": "1c62fe52-0c84-4ee4-8dba-d892c5ad0ab0",
      "host_name": "dfx-a00607964-0011",
      "intercept_num": 230,
      "intercept_status": "canceled",
      "latest_time": 1698715296786,
      "login_type": "ssh",
      "src_ip": "100.85.239.180"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
