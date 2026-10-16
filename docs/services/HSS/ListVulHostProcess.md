# ListVulHostProcess

查询受影响服务器详情-进程列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/{{host_id}}/process`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --host_id
    required    string    path    **参数解释**:
    服务器ID
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --app_name
    optional    string    query    **参数解释**：
    软件名称
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度0-256位
    **默认取值**：
    不涉及
  --container_id
    optional    string    query    **参数解释**：
    受影响容器ID
    **约束限制**：
    不涉及
    **取值范围**：
    字符长度1-128位
    **默认取值**：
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
  --handle_status
    optional    string    query    **参数解释**:
    处置状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unhandled：未处理。
    - handled：已处理。
    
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
```

## 请求示例

1. 执行 `hcloud HSS ListVulHostProcess --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHostProcess --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "host_id": "value",
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "container_id": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud HSS ListVulHostProcess --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].pid
    string    **参数解释**：
    进程id
    **取值范围**：
    字符长度0-256位
  data_list.[N].host_ip
    string    **参数解释**：
    绑定ip
    **取值范围**：
    字符长度0-128位
  data_list.[N].path
    string    **参数解释**：
    自启动项的路径
    **取值范围**：
    字符长度0-256位
  data_list.[N].port_protocol
    string    **参数解释**：
    端口/协议
    **取值范围**：
    字符长度0-32位
  data_list.[N].version
    string    **参数解释**：
    版本
    **取值范围**：
    字符长度0-256位
  data_list.[N].dependency_package
    string    **参数解释**：
    依赖包
    **取值范围**：
    字符长度0-256位
  data_list.[N].cpu_use_rate
    string    **参数解释**：
    cpu使用率
    **取值范围**：
    字符长度0-32位
  total_num
    integer    **参数解释**：
    受影响服务器进程数
    **取值范围**：
    最小值0，最大值10000000总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cpu_use_rate": "0.6",
      "dependency_package": "openssh",
      "host_ip": "192.168.0.171",
      "path": "sshd: /usr/sbin/sshd -D [listener] 0 of 10-60 startups",
      "pid": "1737285",
      "port_protocol": "22/TCP",
      "version": "8.2p1-9.h36.eulerosv2r10"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
