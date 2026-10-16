# BatchScanLocalImage

本地镜像扫描。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/local/batch-scan`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    header    Region ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --end_latest_scan_time
    optional    integer    body    最近一次扫描完成时间结束日期，时间单位：毫秒（ms）
  --end_latest_update_time
    optional    integer    body    创建时间结束日期，时间单位：毫秒（ms）
  --image_info_list.[N].image_digest
    optional    string    body    镜像摘要
  --image_info_list.[N].image_id
    optional    string    body    镜像id
  --image_info_list.[N].image_name
    optional    string    body    镜像名称
  --image_info_list.[N].image_version
    optional    string    body    镜像版本
  --image_name
    optional    string    body    镜像名称
  --image_size
    optional    integer    body    镜像大小
  --image_version
    optional    string    body    镜像版本
  --local_image_type
    optional    string    body    镜像类型，包含如下:
      - other_image : 其他镜像
      - swr_image : swr镜像仓
  --operate_all
    optional    boolean    body    是否扫描全部本地镜像，true扫描所有，非true则不是
  --scan_status
    optional    string    body    扫描状态，包含如下:
      - unscan : 未扫描
      - success : 扫描完成
      - scanning : 扫描中
      - failed : 扫描失败
      - download_failed : 下载失败
      - image_oversized : 镜像超大
  --start_latest_scan_time
    optional    integer    body    最近一次扫描完成时间开始日期，时间单位：毫秒（ms）
  --start_latest_update_time
    optional    integer    body    创建时间开始日期，时间单位：毫秒（ms）
```

## 请求示例

1. 执行 `hcloud HSS BatchScanLocalImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchScanLocalImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_latest_scan_time": 1,
    "end_latest_update_time": 1,
    "image_info_list": [
      {
        "image_digest": "value",
        "image_id": "value",
        "image_name": "value",
        "image_version": "value"
      }
    ],
    "image_name": "value",
    "image_size": 1,
    "image_version": "value",
    "local_image_type": "value",
    "operate_all": true,
    "scan_status": "value",
    "start_latest_scan_time": 1,
    "start_latest_update_time": 1
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

```bash
hcloud HSS BatchScanLocalImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
