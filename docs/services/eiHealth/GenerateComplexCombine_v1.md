# GenerateComplexCombine

将传入的蛋白和小分子拼接成复合物结构

- 云服务：eiHealth（eiHealth）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/eihealth-projects/{{eihealth_project_id}}/drug-common/toolkit/complex-combine`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --eihealth_project_id
    required    string    path    平台项目ID。
  --ligand.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --receptor.file.source
    required    string    body    受体的数据源：外部网络数据（如RCSB在线数据库）、用户私有数据中心、承载租户公共数据（含样例/公共库）
  --ligand.add_hydrogen
    optional    boolean    body    增加氢原子
  --ligand.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --ligand.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --ligand.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --receptor.add_hydrogen
    optional    boolean    body    增加氢原子
  --receptor.file.add_hydrogen
    optional    boolean    body    增加氢原子
  --receptor.file.data
    optional    string    body    文件原始数据，仅数据源为RAW时提供
  --receptor.file.format
    optional    string    body    文件格式，仅支持PDB，仅数据源为RAW时提供
  --receptor.file.url
    optional    string    body    文件URL，当数据源为外部网络数据时为https地址；用户私有数据中心为项目路径、公共数据场景为obs地址
  --receptor.remove_ion
    optional    boolean    body    去除离子
  --receptor.remove_ligand
    optional    boolean    body    去除配体分子
  --receptor.remove_water
    optional    boolean    body    去除水分子
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud eiHealth GenerateComplexCombine/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud eiHealth GenerateComplexCombine/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ligand": {
      "add_hydrogen": true,
      "data": "raw_data",
      "format": "PDB",
      "source": "EXTRANET",
      "url": "https://files.rcsb.org/download/1TQN.pdb"
    },
    "receptor": {
      "add_hydrogen": true,
      "file": {
        "add_hydrogen": true,
        "data": "raw_data",
        "format": "PDB",
        "source": "EXTRANET",
        "url": "https://files.rcsb.org/download/1TQN.pdb"
      },
      "remove_ion": true,
      "remove_ligand": true,
      "remove_water": true
    }
  },
  "path": {
    "eihealth_project_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud eiHealth GenerateComplexCombine/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"REMARK   1 CREATED WITH OPENMM 7.7, 2023-10-31\nCRYST1   48.140   48.140  135.230  90.00  90.00  90.00 P 1           1\nATOM      1  N   ALA A   1      35.884  42.999  47.573  1.00  0.00           N\nATOM      2  H   ALA A   1      35.251  42.514  48.472  1.00  0.00           H\nATOM      3  H2  ALA A   1      34.961  43.642  47.135  1.00  0.00           H\nATOM      4  H3  ALA A   1      36.444  43.875  48.190  1.00  0.00           H\nATOM      5  CA  ALA A   1      36.605  42.605  46.370  1.00  0.00           C\nATOM      6  HA  ALA A   1      36.266  43.206  45.396  1.00  0.00           H\nATOM      7  C   ALA A   1      36.452  41.114  46.099  1.00  0.00           C\nATOM      8  O   ALA A   1      36.341  40.696  44.945  1.00  0.00           O\n...\nHETATM   32  C4  UNL Z   1      -1.619   0.123  -1.621 +0.00 +0.00           C\nHETATM   33  C5  UNL Z   1      -0.461   0.209  -0.648 +0.00 -0.00           C\nHETATM   34  C6  UNL Z   1       0.464   1.262  -0.731 +0.00 +0.00           C\nHETATM   35  C7  UNL Z   1       1.530   1.346   0.178 +0.00 +0.00           C\nHETATM   36  C9  UNL Z   1       1.653   0.391   1.191 +0.00 +0.00           C\nHETATM   37  C10 UNL Z   1       0.748  -0.676   1.263 +0.00 +0.00           C\nHETATM   38  C11 UNL Z   1      -0.302  -0.765   0.348 +0.00 +0.00           C\nHETATM   39  C8  UNL Z   1       2.511   2.436  -0.027 +0.00 +0.00           C\nHETATM   40  O2  UNL Z   1       3.062   3.028   0.891 +0.00 -0.00           O\nHETATM   41  C12 UNL Z   1       2.682   0.463   2.236 +0.00 +0.00           C\nHETATM   42  O4  UNL Z   1       3.273  -0.478   2.728 +0.00 -0.01           O\nHETATM   43  O3  UNL Z   1       2.796   1.722   2.692 +0.00 -0.01           O\nHETATM   44  H12 UNL Z   1       3.751   1.920   2.595 +0.00 +0.00           H\nTER\nENDMDL"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
