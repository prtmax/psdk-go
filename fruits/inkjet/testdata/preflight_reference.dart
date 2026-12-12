// Run from a PSDK checkout with the local Dart package configuration supplied
// using dart --packages=... preflight_reference.dart <output.json>.
import 'dart:convert';
import 'dart:io';
import 'package:psdk_frame_cloud/psdk_frame_cloud.dart';
import '../../../../dart/fruits/inkjet/lib/src/preflight/inkjet_fault_codes.dart';
import '../../../../dart/fruits/inkjet/lib/src/preflight/inkjet_preflight_checker.dart';
import '../../../../dart/fruits/inkjet/lib/src/xsl/xsl_models.dart';

void main(List<String> args) {
  final checker = InkjetPreflightChecker();
  final cases = <List<int>>[];
  final faults = [-1, ...InkjetFaultCode.values.map((f) => f.code), 2, 255, 65535];
  for (final fault in faults) {
    for (final color in CloudColorMode.values) {
      for (var flags = 0; flags < 4; flags++) {
        for (final c in InkjetInkState.values) {
          for (final k in InkjetInkState.values) {
            final status = InkjetXslQueryResult(
              rawFaultCode: fault < 0 ? null : fault,
              faultCode: InkjetFaultCode.fromCode(fault),
              inkboxStatus: InkjetInkboxStatus(
                cyan: InkjetInkCartridgeStatus(kind: CloudSupplyKind.cyanInk, state: c, percent: 50),
                black: InkjetInkCartridgeStatus(kind: CloudSupplyKind.blackInk, state: k, percent: 50),
              ),
            );
            final result = checker.evaluate(status, CloudPrintSettings(
              colorMode: color,
              continueOnLowSupply: flags & 1 != 0,
              fallbackToMonochromeWhenColorEmpty: flags & 2 != 0,
            ));
            cases.add([fault, color.index, flags, c.index, k.index,
              result.outcome.index, result.effectiveColorMode.index, result.checkCode?.code ?? 0]);
          }
        }
      }
    }
  }
  File(args.single).writeAsStringSync(jsonEncode({
    'source': 'Dart InkjetPreflightChecker.evaluate',
    'faults': [for (final f in InkjetFaultCode.values) {
      'code': f.code, 'name': f.name, 'severity': f.severity.name,
      'category': f.category.name, 'description': f.descriptionEn,
      'descriptionZH': f.descriptionZh, 'blocksPrinting': f.blocksByDefault,
    }],
    'cases': cases,
  }));
}
