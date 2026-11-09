# BatchScanSwrImage

镜像仓库镜像批量扫描--接口已废弃。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`POST /v5/{{project_id}}/image/batch-scan`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --image_type
    required    string    body    镜像类型，包含如下:
      - private_image：SWR私有镜像仓库。
      - shared_image：SWR共享镜像仓库。
      - instance_image：SWR企业仓库。
  --end_latest_scan_time
    optional    integer    body    最近一次扫描完成时间结束日期，时间单位：毫秒（ms）
  --end_latest_update_time
    optional    integer    body    创建时间结束日期，时间单位：毫秒（ms）
  --image_info_list.[N].image_name
    optional    string    body    镜像名称
  --image_info_list.[N].image_version
    optional    string    body    镜像版本
  --image_info_list.[N].instance_id
    optional    string    body    企业实例ID
  --image_info_list.[N].instance_url
    optional    string    body    下载企业镜像URL
  --image_info_list.[N].namespace
    optional    string    body    命名空间
  --image_name
    optional    string    body    镜像名称
  --image_size
    optional    integer    body    镜像大小
  --image_version
    optional    string    body    镜像版本
  --latest_version
    optional    boolean    body    仅关注最新版本镜像
  --namespace
    optional    string    body    组织名称
  --operate_all
    optional    boolean    body    若为true全量查询，可筛选条件全部查询，若image_info_list为空，则必填
  --repo_type
    optional    string    body    仓库类型。（该字段已废弃）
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

1. **获取操作参数JSON骨架**

执行 `hcloud HSS BatchScanSwrImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS BatchScanSwrImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_latest_scan_time": 0,
    "end_latest_update_time": 0,
    "image_info_list": [
      {
        "image_name": "string",
        "image_version": "string",
        "instance_id": "string",
        "instance_url": "string",
        "namespace": "string"
      }
    ],
    "image_name": "string",
    "image_size": 0,
    "image_type": "string",
    "image_version": "string",
    "latest_version": true,
    "namespace": "string",
    "operate_all": true,
    "repo_type": "string",
    "scan_status": "string",
    "start_latest_scan_time": 0,
    "start_latest_update_time": 0
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS BatchScanSwrImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
