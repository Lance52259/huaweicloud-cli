# ListRegistryImages

查询仓库镜像列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/image/registries/images`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --end_latest_scan_time
    optional    integer    query    **参数解释**:
    最近一次扫描完成时间的查询结束值，时间单位 毫秒（ms）
    **约束限制**:
    需≥start_latest_scan_time，未传start参数时默认从0开始
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
    **默认取值**:
    不涉及
  --end_latest_sync_time
    optional    integer    query    **参数解释**:
    最近一次同步完成时间的查询结束值，时间单位 毫秒（ms）
    **约束限制**:
    需≥start_latest_sync_time，未传start参数时默认从0开始
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
    **默认取值**:
    不涉及
  --end_latest_update_time
    optional    integer    query    **参数解释**:
    最后更新时间的查询结束值，时间单位 毫秒（ms）
    **约束限制**:
    需≥start_latest_update_time，未传start参数时默认从0开始
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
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
  --has_malicious_file
    optional    boolean    query    **参数解释**:
    是否存在恶意文件
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --has_unsafe_setting
    optional    boolean    query    **参数解释**：
    是否存在基线检查风险
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --has_vul
    optional    boolean    query    **参数解释**：
    是否存在软件漏洞
    **约束限制**:
    不涉及
    **取值范围**：
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --image_name
    optional    string    query    **参数解释**:
    镜像名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --image_size
    optional    integer    query    **参数解释**:
    镜像大小
    **约束限制**:
    取值为非负整数，单位为字节（bytes）
    **取值范围**:
    取值0-2147483547
    **默认取值**:
    不涉及
  --image_type
    optional    string    query    **参数解释**:
    镜像类型
    **约束限制**:
    不涉及
    **取值范围**:
    - private_image：SWR私有镜像。
    - shared_image：SWR共享镜像。
    - instance_image：SWR企业版镜像。
    - harbor：Harbor仓库镜像。
    - jfrog：Jfrog镜像。
    **默认取值**:
    不涉及
  --image_version
    optional    string    query    **参数解释**:
    镜像版本
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-64位
    **默认取值**:
    不涉及
  --instance_id
    optional    string    query    **参数解释**：
    企业仓库实例ID，SWR企业版可以使用该参数，需要到SWR企业版服务中获取
    **约束限制**：
    仅SWR企业版镜像查询有效
    **取值范围**：
    字符长度0-128位
    **默认取值**：
    不涉及
  --instance_name
    optional    string    query    **参数解释**：
    企业仓库实例名称，SWR企业版可以使用该参数，需要到SWR企业版服务中获取
    **约束限制**：
    仅SWR企业版镜像查询有效
    **取值范围**：
    字符长度0-128位
    **默认取值**：
    不涉及
  --is_multarch
    optional    boolean    query    **参数解释**:
    是否是多架构镜像
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --latest_version
    optional    boolean    query    **参数解释**:
    仅关注最新版本镜像
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是。
    - false：否。
    
    **默认取值**:
    false
  --limit
    optional    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    不涉及
    **取值范围**:
    取值1-200
    **默认取值**:
    10
  --namespace
    optional    string    query    **参数解释**:
    组织名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位。
    **默认取值**:
    不涉及
  --offset
    optional    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    默认为0
  --registry_name
    optional    string    query    **参数解释**:
    仓库名称
    **约束限制**:
    不涉及
    **取值范围**:
    字符长度1-128位
    **默认取值**:
    不涉及
  --risky
    optional    boolean    query    **参数解释**:
    有安全风险
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --scan_status
    optional    string    query    **参数解释**:
    扫描状态
    **约束限制**:
    不涉及
    **取值范围**:
    - unscan：未扫描。
    - success：扫描完成。
    - scanning：扫描中。
    - failed：扫描失败。
    - waiting_for_scan：等待扫描。
    
    **默认取值**:
    不涉及
  --severity_level
    optional    string    query    **参数解释**:
    镜像风险程度，在镜像扫描完成后展示
    **约束限制**:
    不涉及
    **取值范围**:
    - Security：安全。
    - Low：低危。
    - Medium：中危。
    - High：高危。
    
    **默认取值**:
    不涉及
  --sort_dir
    optional    string    query    **参数解释**:
    排序的顺序
    **约束限制**:
    不涉及
    **取值范围**:
      - asc：正序
      - desc：倒序
    
    **默认取值**:
    正序排序
  --sort_key
    optional    string    query    **参数解释**:
    可排序字段
    **约束限制**:
    不涉及
    **取值范围**:
    - latest_scan_time：最近扫描时间。
    
    **默认取值**:
    不涉及
  --start_latest_scan_time
    optional    integer    query    **参数解释**:
    最近一次扫描完成时间的查询起始值，时间单位 毫秒（ms）
    **约束限制**:
    需≤end_latest_scan_time，未传end参数时默认查询至当前时间
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
    **默认取值**:
    不涉及
  --start_latest_sync_time
    optional    integer    query    **参数解释**:
    最近一次同步完成时间的查询起始值，时间单位 毫秒（ms）
    **约束限制**:
    需≤end_latest_sync_time，未传end参数时默认查询至当前时间
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
    **默认取值**:
    不涉及
  --start_latest_update_time
    optional    integer    query    **参数解释**:
    最后更新时间的查询起始值，时间单位 毫秒（ms）
    **约束限制**:
    需≤end_latest_update_time，未传end参数时默认查询至当前时间
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
    **默认取值**:
    不涉及
```

## 请求示例

1. 执行 `hcloud HSS ListRegistryImages --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListRegistryImages --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "end_latest_scan_time": 1,
    "end_latest_sync_time": 1,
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
    "is_multarch": true,
    "latest_version": true,
    "limit": 1,
    "namespace": "value",
    "offset": 1,
    "registry_name": "value",
    "risky": true,
    "scan_status": "value",
    "severity_level": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "start_latest_scan_time": 1,
    "start_latest_sync_time": 1,
    "start_latest_update_time": 1
  }
}
```

```bash
hcloud HSS ListRegistryImages --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    **参数解释**:
    满足查询条件的镜像记录总数量
    **取值范围**:
    0-2147483547；单位：个
  data_list.[N].id
    integer    **参数解释**:
    镜像记录的唯一标识ID
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].namespace
    string    **参数解释**:
    组织名称
    **取值范围**:
    字符长度0-64位
  data_list.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].image_id
    string    **参数解释**:
    镜像的唯一标识ID
    **取值范围**:
    字符长度0-64位
  data_list.[N].image_digest
    string    **参数解释**:
    镜像digest
    **取值范围**:
    字符长度0-128位
  data_list.[N].image_version
    string    **参数解释**:
    镜像版本
    **取值范围**:
    字符长度0-64位
  data_list.[N].image_type
    string    **参数解释**:
    镜像类型
    **取值范围**:
    - private_image：SWR私有镜像。
    - shared_image：SWR共享镜像。
    - instance_image：SWR企业版镜像。
    - harbor：Harbor仓库镜像。
    - jfrog：Jfrog镜像。
  data_list.[N].registry_id
    string    **参数解释**:
    镜像所属仓库的唯一标识ID
    **取值范围**:
    字符长度1-64位
  data_list.[N].registry_name
    string    **参数解释**:
    镜像仓库名称
    **取值范围**:
    字符长度1-128位
  data_list.[N].registry_type
    string    **参数解释**：
    镜像仓库类型
    **取值范围**：
    - SwrPrivate：SWR私有。
    - SwrShared：SWR共享。
    - SwrEnterprise：SWR企业。
    - Harbor：Harbor仓库。
    - Jfrog：Jfrog仓库。
    - Other：其他仓库。
  data_list.[N].latest_version
    boolean    是否是最新版本
  data_list.[N].scan_status
    string    **参数解释**：
    扫描状态
    **取值范围**：
    - unscan：未扫描。
    - success：扫描完成。
    - scanning：正在扫描。
    - failed：扫描失败。
    - download_failed：下载失败。
    - image_oversized：镜像超大。
    - waiting_for_scan：等待扫描。
  data_list.[N].scan_failed_desc
    string    **参数解释**：
    扫描失败原因描述
    **取值范围**：
    扫描失败原因code和描述对应关系如下
    - unknown_error：未知错误。
    - authentication_failed：认证失败。
    - download_failed：镜像下载失败。请向技术人员寻求帮助。
    - image_over_sized：镜像大小超限，不支持扫描。建议精简镜像。
    - get_detail_info_not_found：获取镜像详细信息失败，镜像仓中可能已经不存在此镜像。请重新同步最新镜像。
    - image_layer_over_sized：镜像层数超限，不支持扫描。建议精简镜像。
    - schema_v1_not_support：Schema V1镜像不支持扫描。建议升级到V2版本。
    - access_swr_failed：访问SWR服务出错。请向技术人员寻求帮助。
    - swr_authentication_error：缺少SWR授权。请参考镜像授权指导设置权限。
    - failed_to_scan_vulnerability：漏洞扫描失败。
    - failed_to_scan_file：文件扫描失败。
    - failed_to_scan_software：软件扫描失败。
    - failed_to_check_sensitive_information：敏感信息核查失败。
    - failed_to_check_baseline：基线检查失败。
    - failed_to_check_software_compliance：软件合规检查失败。
    - failed_to_query_basic_image_information：基础镜像信息查询失败。
    - failed_to_check_build_cmd：镜像构建指令扫描失败。
    - response_timed_out：响应超时。
    - database_error：数据库错误。
    - failed_to_send_the_scan_request：发送扫描请求失败。
  data_list.[N].scan_failed_code
    string    **参数解释**：
    扫描失败原因code
    **取值范围**：
    扫描失败原因code和描述对应关系如下
    - unknown_error：未知错误。
    - authentication_failed：认证失败。
    - download_failed：镜像下载失败。请向技术人员寻求帮助。
    - image_over_sized：镜像大小超限，不支持扫描。建议精简镜像。
    - get_detail_info_not_found：获取镜像详细信息失败，镜像仓中可能已经不存在此镜像。请重新同步最新镜像。
    - image_layer_over_sized：镜像层数超限，不支持扫描。建议精简镜像。
    - schema_v1_not_support：Schema V1镜像不支持扫描。建议升级到V2版本。
    - access_swr_failed：访问SWR服务出错。请向技术人员寻求帮助。
    - swr_authentication_error：缺少SWR授权。请参考镜像授权指导设置权限。
    - failed_to_scan_vulnerability：漏洞扫描失败。
    - failed_to_scan_file：文件扫描失败。
    - failed_to_scan_software：软件扫描失败。
    - failed_to_check_sensitive_information：敏感信息核查失败。
    - failed_to_check_baseline：基线检查失败。
    - failed_to_check_software_compliance：软件合规检查失败。
    - failed_to_query_basic_image_information：基础镜像信息查询失败。
    - failed_to_check_build_cmd：镜像构建指令扫描失败。
    - response_timed_out：响应超时。
    - database_error：数据库错误。
    - failed_to_send_the_scan_request：发送扫描请求失败。
  data_list.[N].image_size
    integer    **参数解释**:
    镜像大小
    **取值范围**:
    取值0-2147483547，单位为字节（bytes）
  data_list.[N].latest_update_time
    integer    **参数解释**:
    镜像版本最后更新时间，时间单位 毫秒（ms）
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
  data_list.[N].latest_scan_time
    integer    **参数解释**:
    最近扫描时间，时间单位 毫秒（ms）
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
  data_list.[N].latest_sync_time
    integer    **参数解释**:
    最近同步时间，时间单位 毫秒（ms）
    **取值范围**:
    取值0-9223372036854775807 ms（UTC时区，1970-01-01 00:00:00起）
  data_list.[N].vul_num
    integer    **参数解释**:
    镜像扫描出的漏洞总数量
    **取值范围**:
    取值0-2147483647；单位：个
  data_list.[N].unsafe_setting_num
    integer    **参数解释**:
    基线扫描未通过数
    **取值范围**:
    取值0-2147483647；单位：项
  data_list.[N].malicious_file_num
    integer    **参数解释**:
    镜像扫描出的恶意文件数
    **取值范围**:
    取值0-2147483647；单位：个
  data_list.[N].domain_name
    string    **参数解释**:
    拥有者（共享镜像参数）
    **取值范围**:
    字符长度0-128
  data_list.[N].shared_status
    string    **参数解释**：
    共享镜像状态
    **取值范围**：
    - expired：已过期。
    - effective：有效。
  data_list.[N].scannable
    boolean    是否可扫描
  data_list.[N].is_multiple_arch
    boolean    是否是多架构镜像
  data_list.[N].instance_name
    string    **参数解释**:
    SWR企业版镜像所属仓库实例名称
    **取值范围**:
    字符长度0-128
  data_list.[N].instance_id
    string    **参数解释**:
    SWR企业版镜像所属仓库实例的唯一标识ID
    **取值范围**:
    字符长度0-64
  data_list.[N].instance_url
    string    **参数解释**:
    企业版镜像实例URL
    **取值范围**:
    字符长度0-256
  data_list.[N].severity_level
    string    **参数解释**:
    镜像风险程度，在镜像扫描完成后展示
    **取值范围**:
    - Security：安全。
    - Low：低危。
    - Medium：中危。
    - High：高危。
  data_list.[N].association_images.[N].id
    integer    **参数解释**:
    多架构关联镜像的记录唯一标识ID
    **取值范围**:
    最小值0，最大值9223372036854775807
  data_list.[N].association_images.[N].image_id
    string    **参数解释**:
    多架构关联镜像的唯一标识ID
    **取值范围**:
    字符长度0-64位
  data_list.[N].association_images.[N].image_name
    string    **参数解释**:
    镜像名称
    **取值范围**:
    字符长度0-128位
  data_list.[N].association_images.[N].image_version
    string    **参数解释**:
    镜像版本
    **取值范围**:
    字符长度0-64位
  data_list.[N].association_images.[N].image_type
    string    **参数解释**:
    镜像类型
    **取值范围**:
    - private_image：SWR私有镜像。
    - shared_image：SWR共享镜像。
    - instance_image：SWR企业版镜像。
    - harbor：Harbor仓库镜像。
    - jfrog：Jfrog镜像。
  data_list.[N].association_images.[N].namespace
    string    **参数解释**:
    组织名称
    **取值范围**:
    字符长度0-64位
  data_list.[N].association_images.[N].image_digest
    string    **参数解释**:
    镜像digest
    **取值范围**:
    字符长度0-128位
  data_list.[N].association_images.[N].scan_status
    string    **参数解释**：
    扫描状态
    **取值范围**：
    - unscan：未扫描。
    - success：扫描完成。
    - scanning：正在扫描。
    - failed：扫描失败。
    - download_failed：下载失败。
    - image_oversized：镜像超大。
    - waiting_for_scan：等待扫描。
  data_list.[N].association_images.[N].vul_num
    integer    **参数解释**:
    漏洞个数
    **取值范围**:
    取值0-2147483647
  data_list.[N].association_images.[N].unsafe_setting_num
    integer    **参数解释**:
    基线扫描未通过数
    **取值范围**:
    取值0-2147483647
  data_list.[N].association_images.[N].malicious_file_num
    integer    **参数解释**:
    恶意文件数
    **取值范围**:
    取值0-2147483647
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
      "scan_failed_code": "authentication_failed",
      "scan_failed_desc": "认证失败",
      "scan_status": "failed",
      "scannable": true,
      "shared_status": "effective",
      "unsafe_setting_num": 0,
      "vul_num": 0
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
