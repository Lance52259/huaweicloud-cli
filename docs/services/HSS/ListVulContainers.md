# ListVulContainers

查询单个漏洞影响的容器信息。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/vulnerability/containers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --type
    required    string    query    漏洞类型
      - linux_vul : 漏洞类型-linux漏洞
      - windows_vul : 漏洞类型-windows漏洞
      - web_cms : Web-CMS漏洞
      - app_vul : 应用漏洞
      - urgent_vul : 应急漏洞
  --vul_id
    required    string    query    漏洞ID
  --cluster_id
    optional    string    query    集群ID
  --container_name
    optional    string    query    受影响容器名称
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
    optional    string    query    处置状态，包含如下:
      - unhandled ：未处理
      - handled : 已处理
  --limit
    optional    integer    query    每页条数
  --max_scan_time
    optional    integer    query    首次扫描时间最大值
  --min_scan_time
    optional    integer    query    首次扫描时间最小值
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置，必须为数字，取值范围为大于或等于0，默认0
  --severity_level
    optional    string    query    危险程度 ，Critical，High，Medium，Low
  --status
    optional    string    query    漏洞状态
      - vul_status_unfix : 未处理
      - vul_status_ignored : 已忽略
      - vul_status_verified : 验证中
      - vul_status_fixing : 修复中
      - vul_status_fixed : 修复成功
      - vul_status_reboot : 修复成功待重启
      - vul_status_failed : 修复失败
      - vul_status_fix_after_reboot : 请重启主机再次修复
```

## 请求示例

1. 执行 `hcloud HSS ListVulContainers --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListVulContainers --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "container_name": "value",
    "enterprise_project_id": "value",
    "handle_status": "value",
    "limit": 1,
    "max_scan_time": 1,
    "min_scan_time": 1,
    "offset": 1,
    "severity_level": "value",
    "status": "value",
    "type": "value",
    "vul_id": "value"
  }
}
```

```bash
hcloud HSS ListVulContainers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    受影响的容器总数
  data_list.[N].container_id
    string    受漏洞影响的容器id
  data_list.[N].container_name
    string    受影响容器名称
  data_list.[N].severity_level
    string    危险程度
      - Critical : 漏洞cvss评分大于等于9；对应控制台页面的高危
      - High : 漏洞cvss评分大于等于7，小于9；对应控制台页面的中危
      - Medium : 漏洞cvss评分大于等于4，小于7；对应控制台页面的中危
      - Low : 漏洞cvss评分小于4；对应控制台页面的低危
  data_list.[N].cluster_id
    string    受漏洞影响的容器所处集群id
  data_list.[N].cluster_name
    string    受影响容器所处集群名称
  data_list.[N].image_id
    string    受漏洞影响的容器对应镜像id
  data_list.[N].image_name
    string    受影响容器对应镜像名称
  data_list.[N].image_version
    string    镜像版本
  data_list.[N].image_type
    string    镜像类型
  data_list.[N].image_org
    string    所属组织
  data_list.[N].registry_type
    string    仓库类型
  data_list.[N].registry_name
    string    仓库名称
  data_list.[N].host_name
    string    受影响容器对应主机名称
  data_list.[N].status
    string    漏洞状态
      - vul_status_unfix : 未处理
      - vul_status_ignored : 已忽略
      - vul_status_verified : 验证中
      - vul_status_fixing : 修复中
      - vul_status_fixed : 修复成功
      - vul_status_reboot : 修复成功待重启
      - vul_status_failed : 修复失败
      - vul_status_fix_after_reboot : 请重启主机再次修复
  data_list.[N].host_ip
    string    服务器公网ip
  data_list.[N].private_ip
    string    服务器私网ip
  data_list.[N].remark
    string    处置操作的描述信息
  data_list.[N].first_scan_time
    integer    首次扫描时间
  data_list.[N].scan_time
    integer    扫描时间，时间戳单位：毫秒
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "cluster_id": "4ab5e1f3-69ac-40bc-9fc3-099f093334c2",
      "cluster_name": "cyl-test-cluster",
      "container_id": "ffd01b3365c2b422631b64f34f2175374712f744e0530b954eec8a2690a998dd",
      "container_name": "wizardly_zhukovsky",
      "first_scan_time": 1746841758965,
      "host_ip": "192.168.1.1",
      "host_name": "test_host",
      "image_id": "563a0a23-6d2c-43a9-acae-b96d59192f6e",
      "image_name": "swr.cn-north-7.myhuaweicloud.com/scc_hss_container/weblogic",
      "image_org": "scc_hss_container",
      "image_type": "swr_image",
      "image_version": "12.2.1.3-2018",
      "private_ip": "192.168.0.148",
      "registry_name": "private",
      "registry_type": "SwrPrivate",
      "remark": "test",
      "scan_time": 1747021262000,
      "severity_level": "Critical",
      "status": "vul_status_unfix"
    }
  ],
  "total_num": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
