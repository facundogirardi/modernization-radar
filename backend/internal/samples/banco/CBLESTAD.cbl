       IDENTIFICATION DIVISION.
       PROGRAM-ID. CBLESTAD.
      * ESTADISTICAS MENSUALES DE CARTERA (DB2)
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT ARCH-CIERRE ASSIGN TO CIERRE.
       DATA DIVISION.
       FILE SECTION.
       FD  ARCH-CIERRE.
       01  REG-CIERRE.
           05 CIE-PRESTAMO     PIC 9(10).
           05 CIE-ESTADO       PIC X.
           05 CIE-SALDO        PIC S9(11)V99 COMP-3.
           05 CIE-PUNIT        PIC S9(11)V99 COMP-3.
       WORKING-STORAGE SECTION.
           EXEC SQL INCLUDE SQLCA END-EXEC.
       01  WS-FIN              PIC X VALUE 'N'.
       01  WS-PERIODO          PIC 9(6).
       01  WS-FECHA            PIC 9(8).
       01  WS-HABIL            PIC X.
       01  WS-CATEGORIA        PIC X(10).
       01  WS-CANT             PIC S9(9) COMP.
       PROCEDURE DIVISION.
           OPEN INPUT ARCH-CIERRE
           ACCEPT WS-FECHA FROM DATE YYYYMMDD
           CALL 'CBLRUT01' USING WS-FECHA WS-HABIL
           MOVE WS-FECHA(1:6) TO WS-PERIODO
           EXEC SQL
              DELETE FROM PRE_ESTADISTICA WHERE PERIODO = :WS-PERIODO
           END-EXEC
           PERFORM UNTIL WS-FIN = 'S'
              READ ARCH-CIERRE
                 AT END MOVE 'S' TO WS-FIN
                 NOT AT END PERFORM PROCESAR
              END-READ
           END-PERFORM
           EXEC SQL
              SELECT COUNT(*) INTO :WS-CANT FROM PRE_ESTADISTICA
              WHERE PERIODO = :WS-PERIODO
           END-EXEC
           DISPLAY 'CBLESTAD - REGISTROS ' WS-CANT
           CLOSE ARCH-CIERRE
           STOP RUN.
       PROCESAR.
           EVALUATE CIE-ESTADO
              WHEN 'A' MOVE 'AL DIA'     TO WS-CATEGORIA
              WHEN 'V' MOVE 'VENCIDO'    TO WS-CATEGORIA
              WHEN 'M' MOVE 'MOROSO'     TO WS-CATEGORIA
              WHEN 'G' MOVE 'GESTION'    TO WS-CATEGORIA
              WHEN 'J' MOVE 'JUDICIAL'   TO WS-CATEGORIA
              WHEN 'C' MOVE 'CANCELADO'  TO WS-CATEGORIA
              WHEN OTHER MOVE 'OTRO'     TO WS-CATEGORIA
           END-EVALUATE
           EXEC SQL
              UPDATE PRE_ESTADISTICA
                 SET CANTIDAD = CANTIDAD + 1,
                     SALDO = SALDO + :CIE-SALDO
               WHERE PERIODO = :WS-PERIODO
                 AND CATEGORIA = :WS-CATEGORIA
           END-EXEC
           IF SQLCODE = 100
              EXEC SQL
                 INSERT INTO PRE_ESTADISTICA
                    (PERIODO, CATEGORIA, CANTIDAD, SALDO)
                 VALUES (:WS-PERIODO, :WS-CATEGORIA, 1, :CIE-SALDO)
              END-EXEC
           END-IF.
