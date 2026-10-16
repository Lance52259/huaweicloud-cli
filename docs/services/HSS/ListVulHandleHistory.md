# ListVulHandleHistory

查询漏洞历史处置记录列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/handle-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --enterprise_project_id
    required    string    query    企业项目ID
  --limit
    required    integer    query    每页个数
  --offset
    required    integer    query    偏移量
  --asset_value
    optional    string    query    资产重要性，包含如下:
      - important：重要资产
      - common：一般资产
      - test：测试资产
  --cluster_id
    optional    string    query    集群ID
  --group_name
    optional    string    query    服务器组
  --host_ip
    optional    string    query    服务器IP
  --host_name
    optional    string    query    服务器名称
  --private_ip
    optional    string    query    服务器私网IP
  --public_ip
    optional    string    query    服务器公网IP
  --sort_dir
    optional    string    query    排序顺序，若sort_key不为空，设置返回结果按照sort_key升序或降序排序，默认降序排序，包含如下：
      - asc：升序
      - desc：降序
  --sort_key
    optional    string    query    排序字段，包含如下：
      - handle_time：处置时间
  --status
    optional    array<string>    query    漏洞状态，包含如下：
      - vul_status_unfix：未处理
      - vul_status_ignored：已忽略
      - vul_status_verified：验证中
      - vul_status_fixing：修复中
      - vul_status_fixed：修复成功
      - vul_status_reboot：修复成功待重启
      - vul_status_failed：修复失败
      - vul_status_fix_after_reboot：请重启主机再次修复
  --vul_id
    optional    string    query    漏洞ID
  --vul_type
    optional    string    query    漏洞类型，包含如下:
      - linux_vul：Linux漏洞
      - windows_vul：Windows漏洞
      - web_cms：Web-CMS漏洞
      - app_vul：应用漏洞
      - urgent_vul：应急漏洞
```

## 请求示例

1. 执行 `hcloud HSS ListVulHandleHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulHandleHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "asset_value": "value",
    "cluster_id": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "host_ip": "value",
    "host_name": "value",
    "limit": 1,
    "offset": 1,
    "private_ip": "value",
    "public_ip": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "status": [
      "value1"
    ],
    "vul_id": "value",
    "vul_type": "value"
  }
}
```

```bash
hcloud HSS ListVulHandleHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N].id
    string    历史记录唯一id
  data_list.[N].user_name
    string    用户名
  data_list.[N].type
    string    漏洞类型
  data_list.[N].host_id
    string    服务器ID
  data_list.[N].host_name
    string    服务器名称
  data_list.[N].public_ip
    string    服务器公网IP
  data_list.[N].private_ip
    string    服务器私网IP
  data_list.[N].handle_time
    string    处置时间
  data_list.[N].status
    string    处置状态
  data_list.[N].failed_reason
    string    失败原因
  data_list.[N].description
    string    备注
  data_list.[N].vul_id
    string    漏洞ID
  data_list.[N].vul_name
    string    漏洞名称
  data_list.[N].asset_value
    string    资产重要性
  data_list.[N].cve_list.[N].cve_id
    string    cve ID
  data_list.[N].cve_list.[N].cvss
    number    cve评分
  data_list.[N].cve_list.[N].vul_id
    string    漏洞ID
  data_list.[N].app_name
    string    软件名称
  data_list.[N].app_path
    string    应用软件路径
  data_list.[N].app_version
    string    软件版本
  data_list.[N].handle_type
    string    处置类型
  data_list.[N].cluster_id
    string    集群ID
  data_list.[N].container_name
    string    容器名称
  data_list.[N].container_id
    string    容器ID
  total_num
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "app_name": "python3-bind",
      "app_version": "9.11.21-4.h15.eulerosv2r10",
      "asset_value": "common",
      "cve_list": [
        {
          "cve_id": "CVE-2023-50387",
          "cvss": 0
        },
        {
          "cve_id": "CVE-2023-50868",
          "cvss": 0
        }
      ],
      "description": "本次将875个Linux漏洞加入白名单，作为记录便于查看",
      "handle_time": "1737424707845",
      "handle_type": "add_to_whitelist",
      "host_id": "29****064-edfc-4f45-9fe4-0ee****740c9",
      "host_name": "ecs-HSStest-600****51",
      "id": "d6f***20-1d03-4692-b8a5-9795****188e",
      "private_ip": "192.168.0.**",
      "public_ip": "",
      "status": "vul_status_ignored",
      "type": "linux_vul",
      "user_name": "scc_hss_g0*******8_01",
      "vul_id": "EulerOS-SA-2024-1583",
      "vul_name": "EulerOS-SA-2024-1583 bind security update"
    }
  ],
  "total_num": 41496
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
