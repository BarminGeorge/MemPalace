# Scenarios — Setup and training loop

Scenario: Anonymous user starts a training round from setup
  Given the user opens the app without registration
  When they select type "numbers", set length 5 and memorize time 10s, and press "Start"
  Then the app displays the Show phase with a 5-item sequence and a visible countdown from 10s

Scenario: Memorize timer expires automatically
  Given a round is in Show phase with 3s remaining
  When the countdown reaches zero
  Then the app displays the Recall phase with empty inputs

Scenario: User finishes memorizing early
  Given a round is in Show phase
  When they press "I'm ready"
  Then the app displays the Recall phase immediately

Scenario: User loops training until exit
  Given the user sees the Result phase
  When they press "Next"
  Then the app displays a new Show phase with the same settings and a new sequence

Scenario: User exits to setup
  Given the user sees the Result phase
  When they press "Exit"
  Then the app displays the Setup screen with type and slider defaults preserved

Scenario: Refresh mid-round loses stateless round
  Given a round is in Recall phase
  When the user reloads the page
  Then the app displays the Setup screen without restoring the sequence
