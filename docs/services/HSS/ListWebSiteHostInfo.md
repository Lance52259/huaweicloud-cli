# ListWebSiteHostInfo

查询指定Web站点的服务器列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/asset/host/web-site`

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
  --domain
    required    string    query    **参数解释**:
    域名
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-256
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
    字符长度0-64
    **默认取值**:
    不涉及
  --host_name
    optional    string    query    **参数解释**:
    服务器名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度0-64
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
  --part_match
    optional    boolean    query    **参数解释**:
    是否模糊匹配，默认false表示精确匹配
    **约束限制**:
    不涉及
    **取值范围**:
    - true：模糊匹配
    - false：精确匹配
    
    **默认取值**:
    false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ListWebSiteHostInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListWebSiteHostInfo --skeleton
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
    "domain": "value",
    "enterprise_project_id": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "part_match": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ListWebSiteHostInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**
    总数
    **取值范围**
    最小值0，最大值10000
  data_list.[N].agent_id
    string    agent_id
  data_list.[N].host_id
    string    主机id
  data_list.[N].host_name
    string    服务器名称
  data_list.[N].host_ip
    string    服务器ip
  data_list.[N].domain
    string    域名
  data_list.[N].app_name
    string    应用名称
  data_list.[N].path
    string    路径
  data_list.[N].port
    integer    端口
  data_list.[N].bind_addr
    string    绑定地址
  data_list.[N].url_path
    string    url路径
  data_list.[N].uid
    integer    用户id
  data_list.[N].gid
    integer    用户组id
  data_list.[N].mode
    string    文件权限
  data_list.[N].pid
    integer    进程id
  data_list.[N].proc_path
    string    进程路径
  data_list.[N].is_https
    boolean    是否是https
  data_list.[N].cert_issuer
    string    SSL证书颁发者
  data_list.[N].cert_user
    string    SSL证书使用者
  data_list.[N].cert_issue_time
    string    SSL证书颁发时间
  data_list.[N].cert_expired_time
    string    SSL证书截止时间
  data_list.[N].record_time
    integer    扫描时间
  data_list.[N].container_id
    string    容器id
  data_list.[N].container_name
    string    容器名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "agent_id": "xxx",
      "app_name": "xxx",
      "bind_addr": "xxx",
      "cert_expired_time": "2015-07-16T04:10:52Z",
      "cert_issue_time": "2015-07-16T04:10:52Z",
      "cert_issuer": "xxx",
      "cert_user": "xxx",
      "container_id": "xxx",
      "container_name": "xxx",
      "domain": "xxx",
      "gid": 111,
      "host_id": "xxx",
      "host_ip": "xxx",
      "host_name": "xxx",
      "is_https": true,
      "mode": "xxx",
      "path": "xxx",
      "pid": 12121,
      "port": 3123,
      "proc_path": "xxx",
      "record_time": 111,
      "uid": 111,
      "url_path": "xxx"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
