# CheckDrugLigandDifference

计算配体间的3D结构差异

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/ligand/diff3d`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID，您可以在平台单击所需的项目名称，进入项目设置页面查看。
  --file.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --method
    required    string    body    差异计算方法：RMSD、EMD
  --ref_file.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --file.format
    optional    string    body    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  --file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --ref_file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --ref_file.format
    optional    string    body    文件格式，支持PDB、SDF、MOL2、SMI，仅数据源为RAW时提供
  --ref_file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
```

## 请求示例

1. 执行 `hcloud eiHealth CheckDrugLigandDifference/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth CheckDrugLigandDifference/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "file": {
      "data": "value",
      "format": "value",
      "source": "value",
      "url": "value"
    },
    "method": "value",
    "ref_file": {
      "data": "value",
      "format": "value",
      "source": "value",
      "url": "value"
    }
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud eiHealth CheckDrugLigandDifference/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    number    差异值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": 0.9
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
