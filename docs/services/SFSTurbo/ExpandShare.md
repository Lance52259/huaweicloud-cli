# ExpandShare

扩容文件系统。

- 云服务：SFSTurbo（SFSTurbo）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/sfs-turbo/shares/{{share_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --share_id
    required    string    path    文件系统ID
  --extend.new_size
    required    integer    body    扩容后文件系统的新容量，以GiB为单位。
    
    SFS Turbo上一代文件系统规格类型-标准型和性能型，取值范围500~32768 GiB，扩容步长大于等于100 GiB。
    
    SFS Turbo上一代文件系统规格类型-标准型增强版和性能型增强版。容量范围是10240~327680 GiB。扩容步长大于等于100 GiB。
    
    20MB/s/TiB，容量范围是3686~1048576 GiB。容量必须为1.2TiB的倍数，扩容步长需要大于等于1.2TiB，需要将目标容量换算为GiB后需要向下取整。如4.8TiB->4915GiB，8.4TiB->8601GiB。
    
    40MB/s/TiB，容量范围是1228~1048576 GiB。容量必须为1.2TiB的倍数，扩容步长需要大于等于1.2TiB，需要将目标容量换算为GiB后需要向下取整。如4.8TiB->4915GiB，8.4TiB->8601GiB。
    
    125MB/s/TiB、250MB/s/TiB、500MB/s/TiB、1000MB/s/TiB与40MB/s/TiB的容量范围，扩容步长相同。
    
    HPC缓存型文件系统，容量范围是4096~1048576 GiB。扩容步长均为1TiB。需要将目标容量换算为GiB。
  --extend.bss_param.is_auto_pay
    optional    integer    body    是否自动付款
  --extend.new_bandwidth
    optional    integer    body    带宽的目标值，单位：GB。仅HPC缓存型支持带宽扩缩。
    支持的带宽值为：2、4、8、16、24、32、48。
```

## 请求示例

1. 执行 `hcloud SFSTurbo ExpandShare --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SFSTurbo ExpandShare --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "extend": {
      "bss_param": {
        "is_auto_pay": 1
      },
      "new_bandwidth": 1,
      "new_size": 1
    }
  },
  "path": {
    "project_id": "value",
    "share_id": "value"
  }
}
```

```bash
hcloud SFSTurbo ExpandShare --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    SFS Turbo文件系统ID。
  name
    string    SFS Turbo文件系统名称。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "67d4bd5e-7b2f-4c24-9a0b-c0038940c6f8",
  "name": "sfs-turbo-test"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
