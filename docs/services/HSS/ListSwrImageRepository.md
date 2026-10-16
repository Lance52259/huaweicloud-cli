# ListSwrImageRepository

查询swr镜像仓库镜像列表,如果需要从swr同步最新镜像，需要先调用“从swr同步镜像”接口。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/swr-repository`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --image_type
    required    string    query    镜像类型，包含如下:
      - private_image : 私有镜像仓库
      - shared_image : 共享镜像仓库
      - local_image : 本地镜像
      - instance_image : 企业镜像
  --end_latest_scan_time
    optional    integer    query    最近一次扫描完成时间结束日期，时间单位：毫秒（ms）
  --end_latest_update_time
    optional    integer    query    创建时间结束日期，时间单位：毫秒（ms）
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --has_malicious_file
    optional    boolean    query    是否存在恶意文件
  --has_unsafe_setting
    optional    boolean    query    是否存在基线检查
  --has_vul
    optional    boolean    query    是否存在软件漏洞
  --image_name
    optional    string    query    镜像名称
  --image_size
    optional    integer    query    镜像大小
  --image_version
    optional    string    query    镜像版本
  --instance_id
    optional    string    query    企业仓库实例ID，swr共享版无需使用该参数
  --instance_name
    optional    string    query    企业镜像实例名称
  --latest_version
    optional    boolean    query    仅关注最新版本镜像
  --limit
    optional    integer    query    每页显示数量
  --namespace
    optional    string    query    组织名称
  --offset
    optional    integer    query    偏移量：指定返回记录的开始位置
  --scan_status
    optional    string    query    扫描状态，包含如下:
      - unscan : 未扫描
      - success : 扫描完成
      - scanning : 扫描中
      - failed : 扫描失败
      - waiting_for_scan : 等待扫描
  --start_latest_scan_time
    optional    integer    query    最近一次扫描完成时间开始日期，时间单位：毫秒（ms）
  --start_latest_update_time
    optional    integer    query    创建时间开始日期，时间单位：毫秒（ms）
```

## 请求示例

1. 执行 `hcloud HSS ListSwrImageRepository --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListSwrImageRepository --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_latest_scan_time": 1,
    "end_latest_update_time": 1,
    "enterprise_project_id": "value",
    "has_malicious_file": true,
    "has_unsafe_setting": true,
    "has_vul": true,
    "image_name": "value",
    "image_size": 1,
    "image_type": "value",
    "image_version": "value",
    "instance_id": "value",
    "instance_name": "value",
    "latest_version": true,
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "scan_status": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1
  }
}
```

```bash
hcloud HSS ListSwrImageRepository --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].id
    integer    id
  data_list.[N].namespace
    string    命名空间
  data_list.[N].image_name
    string    镜像名称
  data_list.[N].image_id
    string    镜像id
  data_list.[N].image_digest
    string    镜像digest
  data_list.[N].image_version
    string    镜像版本
  data_list.[N].image_type
    string    镜像类型，包含如下2种。
      - private_image ：私有镜像。
      - shared_image ：共享镜像。
  data_list.[N].latest_version
    boolean    是否是最新版本
  data_list.[N].scan_status
    string    扫描状态，包含如下2种。
      - unscan ：未扫描。
      - success ：扫描完成。
      - scanning ：正在扫描。
      - failed ：扫描失败。
      - download_failed ：下载失败。
      - image_oversized ：镜像超大。
      - waiting_for_scan ：等待扫描。
  data_list.[N].scan_failed_desc
    string    扫描失败原因，包含如下14种。
      - "unknown_error" :未知错误
      - "authentication_failed":认证失败
      - "download_failed":镜像下载失败
      - "image_over_sized":镜像大小超限
      - "image_oversized":镜像超大
      - "failed_to_scan_vulnerability":漏洞扫描失败
      - "failed_to_scan_file":文件扫描失败
      - "failed_to_scan_software":软件扫描失败
      - "failed_to_check_sensitive_information":敏感信息核查失败
      - "failed_to_check_baseline":基线检查失败
      - "failed_to_check_software_compliance":软件合规检查失败
      - "failed_to_query_basic_image_information":基础镜像信息查询失败
      - "response_timed_out":响应超时
      - "database_error" : 数据库错误
      - "failed_to_send_the_scan_request" : 发送扫描请求失败
  data_list.[N].image_size
    integer    镜像大小
  data_list.[N].latest_update_time
    integer    镜像版本最后更新时间，时间单位：毫秒（ms）
  data_list.[N].latest_scan_time
    integer    最近扫描时间，时间单位：毫秒（ms）
  data_list.[N].vul_num
    integer    漏洞个数
  data_list.[N].unsafe_setting_num
    integer    基线扫描未通过数
  data_list.[N].malicious_file_num
    integer    恶意文件数
  data_list.[N].domain_name
    string    拥有者（共享镜像参数）
  data_list.[N].shared_status
    string    共享镜像状态，包含如下2种。
      - expired ：已过期。
      - effective ：有效。
  data_list.[N].scannable
    boolean    是否可扫描
  data_list.[N].instance_name
    string    企业版镜像实例名称
  data_list.[N].instance_id
    string    企业版镜像实例ID
  data_list.[N].instance_url
    string    企业版镜像实例URL
  data_list.[N].association_images.[N].image_name
    string    镜像名称
  data_list.[N].association_images.[N].image_version
    string    镜像版本
  data_list.[N].association_images.[N].image_type
    string    镜像类型
  data_list.[N].association_images.[N].namespace
    string    命名空间
  data_list.[N].association_images.[N].image_digest
    string    镜像digest
  data_list.[N].association_images.[N].scan_status
    string    扫描状态，包含如下2种。
      - unscan ：未扫描。
      - success ：扫描完成。
      - scanning ：正在扫描。
      - failed ：扫描失败。
      - download_failed ：下载失败。
      - image_oversized ：镜像超大。
      - waiting_for_scan ：等待扫描。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "id": 111,
      "image_digest": "sha256:cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_id": "cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_name": "centos7",
      "image_size": 1000,
      "image_type": "private_image",
      "image_version": "common",
      "instance_id": "",
      "instance_name": "",
      "instance_url": "",
      "latest_scan_time": 1691748641788,
      "latest_update_time": 1687664346000,
      "latest_version": false,
      "malicious_file_num": 0,
      "namespace": "aaa",
      "scan_status": "success",
      "scannable": true,
      "unsafe_setting_num": 1,
      "vul_num": 111
    },
    {
      "domain_name": "scc_cgs_XXX",
      "id": 222,
      "image_digest": "sha256:cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_id": "cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_name": "mysql",
      "image_size": 1000,
      "image_type": "shared_image",
      "image_version": "5.5",
      "instance_id": "",
      "instance_name": "",
      "instance_url": "",
      "latest_scan_time": 1691748641788,
      "latest_update_time": 1687664346000,
      "latest_version": false,
      "malicious_file_num": 0,
      "namespace": "aaa",
      "scan_status": "success",
      "scannable": true,
      "shared_status": "effective",
      "unsafe_setting_num": 1,
      "vul_num": 111
    },
    {
      "domain_name": "scc_cgs_XXX",
      "id": 333,
      "image_digest": "sha256:cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_id": "cebcdacde18091448a5040dc55bb1a9f6540b093db8XXXXXX",
      "image_name": "mysql",
      "image_size": 1000,
      "image_type": "shared_image",
      "image_version": "5.5",
      "instance_id": "",
      "instance_name": "企业实例名称",
      "instance_url": "",
      "latest_scan_time": 1691748641788,
      "latest_update_time": 1687664346000,
      "latest_version": false,
      "malicious_file_num": 0,
      "namespace": "aaa",
      "scan_status": "success",
      "scannable": true,
      "shared_status": "effective",
      "unsafe_setting_num": 1,
      "vul_num": 111
    }
  ],
  "total_num": 3
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
