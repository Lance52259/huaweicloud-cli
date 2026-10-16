# ListCompositeHosts

查询全部防护域名列表，包括云模式和独享模式

- 云服务：WAF（WAF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/composite-waf/host`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    optional    string    query    您可以通过调用企业项目管理服务（EPS）的查询企业项目列表接口（ListEnterpriseProject）查询企业项目id。默认值为0，表示默认企业项目。若需要查询当前用户所有企业项目绑定的资源信息，请传参all_granted_eps。
    
    缺省值：0
  --hostname
    optional    string    query    域名名称
  --is_https
    optional    boolean    query    域名是否使用HTTPS
  --page
    optional    integer    query    分页查询时，返回第几页数据。默认值为1，表示返回第1页数据。
  --pagesize
    optional    integer    query    分页查询时，每页包含多少条结果。范围1-100，默认值为10，表示每页包含10条结果。如果需要一次查全部域名，该参数值填-1。
  --policyname
    optional    string    query    防护策略名称
  --protect_status
    optional    integer    query    **参数解释：**
    域名防护状态标识，用于指定域名在WAF中的防护运行状态
    **约束限制：**
    不涉及
    **取值范围：**
     - -1：bypass，该域名的请求直接到达其后端服务器，不再经过WAF
     - 0：暂停防护，WAF只转发该域名的请求，不做攻击检测
     - 1：开启防护，WAF根据您配置的策略进行攻击检测
    **默认取值：**
    不涉及
  --waf_type
    optional    string    query    域名所属WAF模式
```

## 请求示例

1. 执行 `hcloud WAF ListCompositeHosts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WAF ListCompositeHosts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "hostname": "value",
    "is_https": true,
    "page": 1,
    "pagesize": 1,
    "policyname": "value",
    "protect_status": 1,
    "waf_type": "value"
  }
}
```

```bash
hcloud WAF ListCompositeHosts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    所有防护域名的数量
  cloud_total
    integer    云模式防护域名的数量
  premium_total
    integer    独享模式防护域名的数量
  items.[N].id
    string    域名id
  items.[N].hostid
    string    域名id
  items.[N].hostname
    string    创建的云模式防护域名
  items.[N].policyid
    string    策略id
  items.[N].access_code
    string    cname前缀
  items.[N].protect_status
    integer    **参数解释：**
    域名防护状态标识，用于指定域名在WAF中的防护运行状态
    **约束限制：**
    不涉及
    **取值范围：**
     - -1：bypass，该域名的请求直接到达其后端服务器，不再经过WAF
     - 0：暂停防护，WAF只转发该域名的请求，不做攻击检测
     - 1：开启防护，WAF根据您配置的策略进行攻击检测
    
    **默认取值：**
    不涉及
  items.[N].access_status
    integer    **参数解释：**
    域名接入状态
    **约束限制：**
    不涉及
    **取值范围：**
     - 0: 未接入
     - 1: 已接入
    
    **默认取值：**
    不涉及
  items.[N].proxy
    boolean    防护域名是否使用代理 
     - false：不使用代理 
     - true：使用代理
  items.[N].timestamp
    integer    创建防护域名的时间
  items.[N].paid_type
    string    **参数解释：**
    套餐付费模式标识，用于指定套餐的计费方式
    **约束限制：**
    不涉及
    **取值范围：**
     - prePaid:包周期模式
     - postPaid:按需模式
    
    **默认取值：**
    prePaid
  items.[N].flag.pci_3ds
    string    是否开启pci_3ds合规认证 
     - true：开启 
     - false：不开启
  items.[N].flag.pci_dss
    string    是否开启pci_dss合规认证 
     - true：开启 
     - false：不开启
  items.[N].flag.cname
    string    old：代表域名使用的老的cname，new：代表域名使用新的cname
  items.[N].flag.is_dual_az
    string    域名是否开启ipv6 
     - true：开启 
     - false：不开启
  items.[N].flag.ipv6
    string    域名是否开启ipv6 
     - true：开启 
     - false：不开启
  items.[N].waf_type
    string    域名所属WAF模式,cloud为云模式，premium为独享模式
  items.[N].web_tag
    string    网站名称，对应WAF控制台域名详情中的网站名称
  items.[N].access_progress.[N].step
    integer    步骤 
     - 1: 指回源IP加白 
     - 2: 指本地验证 
     - 3：指修改DNS解析
  items.[N].access_progress.[N].status
    integer    **参数解释：**
    步骤完成状态标识，用于指示对应步骤的完成情况
    **约束限制：**
    不涉及
    **取值范围：**
     - 0：未完成这个步骤
     - 1：已完成这个步骤
    **默认取值：**
    不涉及
  items.[N].premium_waf_instances.[N].id
    string    引擎实例id
  items.[N].premium_waf_instances.[N].name
    string    引擎实例名
  items.[N].premium_waf_instances.[N].accessed
    boolean    引擎实例是否已接入，false：未接入；true：已接入
  items.[N].description
    string    域名描述
  items.[N].exclusive_ip
    boolean    是否使用独享ip 
     - true：使用独享ip 
     - false：不使用独享ip
  items.[N].region
    string    华为云区域ID，控制台创建的域名会携带此参数，api调用创建的域名此参数为空，可以通过华为云上地区和终端节点文档查询区域ID对应的中文名称
  items.[N].server.[N].front_protocol
    string    **参数解释：**
    客户端请求访问防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  items.[N].server.[N].back_protocol
    string    **参数解释：**
    WAF转发客户端请求到防护域名源站服务器的协议
    **约束限制：**
    不涉及
    **取值范围：**
     - HTTP: HTTP协议
     - HTTPS: HTTPS协议
    
    **默认取值：**
    不涉及
  items.[N].server.[N].weight
    integer    源站权重，负载均衡算法将按该权重将请求分配给源站，默认值是1，云模式的冗余字段
  items.[N].server.[N].address
    string    客户端访问的源站服务器的IP地址
  items.[N].server.[N].port
    integer    WAF转发客户端请求到源站服务的业务端口
  items.[N].server.[N].type
    string    **参数解释：**
    源站地址类型，为ipv4或ipv6
    **约束限制：**
    不涉及
    **取值范围：**
    - ipv4 
    - ipv6
    
    **默认取值：**
    不涉及
  items.[N].server.[N].vpc_id
    string    VPC id,通过以下步骤获取VPC id： 
     - 1.找到独享引擎所在的虚拟私有云名称，VPC\子网这一列就是VPC的名称：登录WAF的控制台->单击系统管理->独享引擎->VPC\子网 
     - 2.登录虚拟私有云 VPC控制台->虚拟私有云->单击虚拟私有云的名称->基本信息的ID
  items.[N].enterprise_project_id
    string    企业项目id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "cloud_total": 1,
  "items": [
    {
      "access_code": "1b18879b9d064f8bbcbf8abce7294cac",
      "access_status": 0,
      "description": "",
      "exclusive_ip": false,
      "flag": {
        "cname": "new",
        "ipv6": "false",
        "is_dual_az": "true",
        "pci_3ds": "false",
        "pci_dss": "false"
      },
      "hostid": "31af669f567246c289771694f2112289",
      "hostname": "www.demo.com",
      "id": "31af669f567246c289771694f2112289",
      "paid_type": "prePaid",
      "policyid": "41cba8aee2e94bcdbf57460874205494",
      "protect_status": 0,
      "proxy": false,
      "region": "cn-north-4",
      "timestamp": 1650527546454,
      "waf_type": "cloud",
      "web_tag": ""
    }
  ],
  "premium_total": 0,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
