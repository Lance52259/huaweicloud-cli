# BatchExportLocalVulTask

本地镜像漏洞批量导出（支持全量导出）。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/local-vulnerability/export`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    Region ID
  --export_size
    required    integer    query    导出数据条数
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --end_latest_scan_time
    optional    integer    body    最近一次扫描完成时间结束日期，时间单位 毫秒（ms）
  --end_latest_update_time
    optional    integer    body    创建时间结束日期，时间单位 毫秒（ms）
  --handle_status
    optional    string    body    漏洞处置状态，包含如下:
      - unhandled ：未处理
      - handled : 已处理
  --has_container
    optional    boolean    body    **参数解释**:
    是否存在容器
    **约束限制**:
    不涉及
    **取值范围**:
    - true：是。
    - false：否。
    
    **默认取值**:
    不涉及
  --image_id_list.[N]
    optional    array<string>    body    要导出的镜像信息列表，operate_all参数为false时需要填写批量查询条件,image_id 镜像id，唯一镜像标识（注：对私有镜像和共享镜像来说是镜像列表返回的id）
  --image_name
    optional    string    body    镜像名称
  --image_size
    optional    integer    body    镜像大小
  --image_version
    optional    string    body    镜像版本
  --operate_all
    optional    boolean    body    若为true全量查询，可筛选条件全部查询
  --scan_status
    optional    string    body    **参数解释**:
    扫描状态
    **约束限制**:
    不涉及
    **取值范围**:
      - unscan : 未扫描。
      - success : 扫描完成。
      - scanning : 扫描中。
      - failed : 扫描失败。
      - download_failed : 下载失败。
      - image_oversized : 镜像超大。
      - waiting_for_scan : 等待扫描。
      - image_scan_stop : 扫描终止。
    **默认取值**:
    不涉及
  --start_latest_scan_time
    optional    integer    body    最近一次扫描完成时间开始日期，时间单位 毫秒（ms）
  --start_latest_update_time
    optional    integer    body    创建时间开始日期，时间单位 毫秒（ms）
  --vul_id_list.[N]
    optional    array<string>    body    导出镜像漏洞时的漏洞id列表
  --vul_type
    optional    string    body    漏洞类型，包含如下：
      -linux_vul : linux漏洞
      -app_vul : 应用漏洞
```

## 请求示例

1. 执行 `hcloud HSS BatchExportLocalVulTask --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchExportLocalVulTask --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_latest_scan_time": 1,
    "end_latest_update_time": 1,
    "handle_status": "value",
    "has_container": true,
    "image_id_list": [
      {}
    ],
    "image_name": "value",
    "image_size": 1,
    "image_version": "value",
    "operate_all": true,
    "scan_status": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1,
    "vul_id_list": [
      {}
    ],
    "vul_type": "value"
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "export_size": 1
  }
}
```

```bash
hcloud HSS BatchExportLocalVulTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  record_total_num
    integer    **参数解释**:
    导出记录总数
    **取值范围**:
    最小值0，最大值2147483647
  task_id
    string    **参数解释**:
    导出任务ID
    **取值范围**:
    字符长度1-256位
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "record_total_num": 1,
  "task_id": "asdwwqdtut01"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
