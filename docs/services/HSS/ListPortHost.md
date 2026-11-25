# ListPortHost

查询具备该端口的主机/容器的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/ports/detail`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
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
  --port
    required    integer    query    **参数解释**:
    端口号
    **约束限制**:
    不涉及
    **取值范围**:
    最小值1，最大值65535（TCP/UDP标准端口范围）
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
  --type
    optional    string    query    **参数解释**:
    端口类型
    **约束限制**:
    不涉及
    **取值范围**:
    TCP、UDP
    **默认取值**:
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListPortHost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListPortHost --skeleton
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
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "port": 1,
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListPortHost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    机器总数
    **取值范围**:
    最小值0， 最大值10000
  data_list.[N].container_id
    string    **参数解释**:
    容器ID
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_id
    string    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
  data_list.[N].host_ip
    string    **参数解释**:
    服务器IP
    **取值范围**:
    字符长度1-128位
  data_list.[N].host_name
    string    **参数解释**:
    服务器名称
    **取值范围**:
    字符长度1-256位
  data_list.[N].laddr
    string    **参数解释**:
    端口的监听IP地址（0.0.0.0表示监听所有网卡）
    **取值范围**:
    支持IPv4或IPv6格式，IPv4长度7-15位，IPv6长度15-39位
  data_list.[N].path
    string    **参数解释**:
    占用当前端口的进程对应的可执行文件绝对路径
    **取值范围**:
    字符长度0-512位
  data_list.[N].pid
    integer    **参数解释**:
    占用当前端口的进程ID
    **取值范围**:
    非负整数，最小值0（无对应进程时为0）；单位：个
  data_list.[N].port
    integer    **参数解释**:
    端口的具体编号
    **取值范围**:
    1-65535（TCP/UDP标准端口范围）
  data_list.[N].status
    string    状态
  data_list.[N].type
    string    **参数解释**:
    端口类型
    **取值范围**:
    目前包括TCP，UDP两种
  data_list.[N].container_name
    string    **参数解释**：
    容器实例名称，只有容器类型的告警有
    **取值范围**：
    字符长度1-256位
  data_list.[N].agent_id
    string    **参数解释**:
    主机上安装的杀毒Agent的唯一标识ID，用于关联主机与杀毒服务
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "03jjj-xxxx-xxxx-wwwsedf",
      "container_id": "ce794b8a6-xxxx-xxxx-xxxxx-36bedf2c7a4f6083fb82e5bbc82709b50018",
      "container_name": "hss_imagescan_W73V1WO6",
      "host_id": "03117200-xxxx-xxxx-xxxx-a89a10e66dbe",
      "host_ip": "192.168.0.1",
      "host_name": "ecs-eule",
      "laddr": "0.0.0.0",
      "path": "C:\\Windows\\system32\\svchost.exe",
      "port": 888,
      "status": "unknow",
      "type": "UDP"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
