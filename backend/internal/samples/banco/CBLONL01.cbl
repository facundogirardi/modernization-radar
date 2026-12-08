       IDENTIFICATION DIVISION.
       PROGRAM-ID. CBLONL01.
      * TRANSACCION CICS CC01: CONSULTA DE SALDO DE CUENTA
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01  WS-CUENTA           PIC 9(10).
       01  WS-RESP             PIC S9(8) COMP.
       01  WS-REG-CTA.
           05 RC-CUENTA        PIC 9(10).
           05 RC-SALDO         PIC S9(11)V99 COMP-3.
           05 RC-FECHA         PIC 9(8).
       01  WS-HABIL            PIC X.
       01  WS-MENSAJE          PIC X(60).
       PROCEDURE DIVISION.
           EXEC CICS RECEIVE MAP('CC01M') MAPSET('CC01S')
                RESP(WS-RESP)
           END-EXEC
           IF WS-RESP NOT = DFHRESP(NORMAL)
              MOVE 'INGRESE EL NUMERO DE CUENTA' TO WS-MENSAJE
              PERFORM ENVIAR
           END-IF
           EXEC CICS READ FILE('CTAVSAM') INTO(WS-REG-CTA)
                RIDFLD(WS-CUENTA) RESP(WS-RESP)
           END-EXEC
           EVALUATE TRUE
              WHEN WS-RESP = DFHRESP(NOTFND)
                 MOVE 'CUENTA INEXISTENTE' TO WS-MENSAJE
              WHEN WS-RESP NOT = DFHRESP(NORMAL)
                 MOVE 'ERROR AL LEER LA CUENTA' TO WS-MENSAJE
              WHEN OTHER
                 EXEC CICS LINK PROGRAM('CBLRUT01')
                      COMMAREA(RC-FECHA)
                 END-EXEC
                 MOVE SPACES TO WS-MENSAJE
           END-EVALUATE
           PERFORM ENVIAR.
       ENVIAR.
           EXEC CICS SEND MAP('CC01M') MAPSET('CC01S') ERASE
           END-EXEC
           EXEC CICS RETURN TRANSID('CC01') END-EXEC.
